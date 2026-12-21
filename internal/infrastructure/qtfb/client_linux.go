//go:build linux

package qtfb

import (
	"fmt"
	"image"
	"sync"

	"golang.org/x/sys/unix"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
)

// SocketPath is where AppLoad listens for qtfb clients.
const SocketPath = "/tmp/qtfb.sock"

const (
	shmPathFormat = "/dev/shm/qtfb_%d"
	tapQueue      = 8
)

// Screen is a connected qtfb window.
type Screen struct {
	fd       int
	shm      []byte
	log      application.Logger
	mu       sync.Mutex
	rotation domain.Rotation
	taps     chan image.Point
	closed   chan struct{}
	once     sync.Once
}

// Open connects with the key AppLoad put in QTFB_KEY and maps the surface.
func Open(key int32, log application.Logger) (*Screen, error) {
	fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_SEQPACKET, 0)
	if err != nil {
		return nil, fmt.Errorf("qtfb socket: %w", err)
	}
	shm, err := handshake(fd, key)
	if err != nil {
		unix.Close(fd)
		return nil, err
	}
	s := &Screen{fd: fd, shm: shm, log: log, rotation: domain.RotationUpright,
		taps: make(chan image.Point, tapQueue), closed: make(chan struct{})}
	go s.read()
	return s, nil
}

func handshake(fd int, key int32) ([]byte, error) {
	if err := unix.Connect(fd, &unix.SockaddrUnix{Name: SocketPath}); err != nil {
		return nil, fmt.Errorf("qtfb connect %s: %w", SocketPath, err)
	}
	if err := send(fd, encodeInit(key)); err != nil {
		return nil, fmt.Errorf("qtfb init: %w", err)
	}
	reply := make([]byte, serverMessage)
	n, _, err := unix.Recvfrom(fd, reply, 0)
	if err != nil {
		return nil, fmt.Errorf("qtfb init reply: %w", err)
	}
	shmKey, size, err := decodeInitReply(reply[:n])
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf(shmPathFormat, shmKey)
	shmFd, err := unix.Open(path, unix.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("qtfb open %s: %w", path, err)
	}
	defer unix.Close(shmFd)
	shm, err := unix.Mmap(shmFd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("qtfb map %s: %w", path, err)
	}
	return shm, nil
}

func send(fd int, m []byte) error {
	for {
		if err := unix.Send(fd, m, 0); err != unix.EINTR {
			return err
		}
	}
}

// Show packs a frame into the surface and asks for a full refresh. The
// rotation is kept so taps can be turned back into frame coordinates.
func (s *Screen) Show(frame *image.RGBA, r domain.Rotation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := Pack(s.shm, frame, r); err != nil {
		return err
	}
	s.rotation = r
	return send(s.fd, encodeUpdateAll())
}

// Taps delivers touch and pen releases in frame coordinates.
func (s *Screen) Taps() <-chan image.Point { return s.taps }

// Closed is closed when AppLoad closes the window or the socket fails.
func (s *Screen) Closed() <-chan struct{} { return s.closed }

// Close tells AppLoad the app is leaving and releases the surface.
func (s *Screen) Close() {
	s.once.Do(func() { close(s.closed) })
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = send(s.fd, encodeTerminate())
	_ = unix.Munmap(s.shm)
	_ = unix.Close(s.fd)
}

// read waits for server messages until the window closes. A zero-length
// read is the server going away.
func (s *Screen) read() {
	defer func() {
		if p := recover(); p != nil {
			s.log.Printf("qtfb reader panicked: %v", p)
		}
		s.once.Do(func() { close(s.closed) })
	}()
	buf := make([]byte, serverMessage)
	for {
		n, _, err := unix.Recvfrom(s.fd, buf, 0)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			s.log.Printf("qtfb read: %v", err)
			return
		}
		if n == 0 {
			s.log.Printf("qtfb window closed")
			return
		}
		if code, ok := decodeRotation(buf[:n]); ok {
			s.log.Printf("qtfb: AppLoad reports rotation %d (0 upright, 1 left, 2 right, 3 half turn)", code)
			continue
		}
		if buf[0] != msgUserInput {
			s.log.Printf("qtfb: ignored message type %d", buf[0])
			continue
		}
		x, y, ok := decodeTap(buf[:n])
		if !ok {
			continue
		}
		s.mu.Lock()
		p := ToFrame(image.Pt(x, y), s.rotation)
		s.mu.Unlock()
		select {
		case s.taps <- p:
		default:
		}
	}
}
