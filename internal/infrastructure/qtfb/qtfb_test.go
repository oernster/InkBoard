package qtfb

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"testing"

	"remarkablepro-display/internal/domain"
)

func landscape() *image.RGBA {
	return image.NewRGBA(image.Rect(0, 0, SurfaceWidth, SurfaceHeight))
}

func pixelAt(buf []byte, x, y int) uint16 {
	return binary.LittleEndian.Uint16(buf[(y*SurfaceWidth+x)*BytesPerPixel:])
}

func TestPackPlacesTheFrameAndPacksRGB565(t *testing.T) {
	t.Parallel()
	src := landscape()
	// The frame's top-left pixel is pure red; its bottom-left is pure blue.
	src.SetRGBA(0, 0, color.RGBA{0xff, 0, 0, 0xff})
	src.SetRGBA(0, SurfaceHeight-1, color.RGBA{0, 0, 0xff, 0xff})
	const red, blue = 0xf800, 0x001f
	cases := []struct {
		rotation      domain.Rotation
		redAt, blueAt image.Point
	}{
		// Upright copies the frame as it is.
		{domain.RotationUpright, image.Pt(0, 0), image.Pt(0, SurfaceHeight-1)},
		// Half a turn puts each corner at the opposite one.
		{domain.RotationHalf, image.Pt(SurfaceWidth-1, SurfaceHeight-1), image.Pt(SurfaceWidth-1, 0)},
	}
	for _, c := range cases {
		buf := make([]byte, SurfaceBytes)
		if err := Pack(buf, src, c.rotation); err != nil {
			t.Fatalf("%d: %v", c.rotation, err)
		}
		if got := pixelAt(buf, c.redAt.X, c.redAt.Y); got != red {
			t.Errorf("%d: red pixel %#04x", c.rotation, got)
		}
		if got := pixelAt(buf, c.blueAt.X, c.blueAt.Y); got != blue {
			t.Errorf("%d: blue pixel %#04x", c.rotation, got)
		}
		if got := ToFrame(c.redAt, c.rotation); got != (image.Point{}) {
			t.Errorf("%d: ToFrame(%v) = %v, want the frame's origin", c.rotation, c.redAt, got)
		}
	}
}

func TestToFrameInvertsPack(t *testing.T) {
	t.Parallel()
	src := landscape()
	frame := image.Pt(2000, 1500)
	src.SetRGBA(frame.X, frame.Y, color.RGBA{0xff, 0xff, 0xff, 0xff})
	for _, r := range []domain.Rotation{domain.RotationUpright, domain.RotationHalf} {
		buf := make([]byte, SurfaceBytes)
		_ = Pack(buf, src, r)
		for y := 0; y < SurfaceHeight; y++ {
			for x := 0; x < SurfaceWidth; x++ {
				if pixelAt(buf, x, y) != 0 {
					if got := ToFrame(image.Pt(x, y), r); got != frame {
						t.Errorf("%d: surface (%d,%d) maps back to %v, want %v", r, x, y, got, frame)
					}
				}
			}
		}
	}
}

func TestPackRefusesWrongSizesAndRotations(t *testing.T) {
	t.Parallel()
	portrait := image.NewRGBA(image.Rect(0, 0, SurfaceHeight, SurfaceWidth))
	if err := Pack(make([]byte, SurfaceBytes), portrait, domain.RotationUpright); !errors.Is(err, ErrFrameSize) {
		t.Errorf("portrait frame: %v", err)
	}
	if err := Pack(make([]byte, SurfaceBytes), image.NewRGBA(image.Rect(0, 0, 10, 10)), domain.RotationUpright); !errors.Is(err, ErrFrameSize) {
		t.Errorf("small frame: %v", err)
	}
	if err := Pack(make([]byte, SurfaceBytes-1), landscape(), domain.RotationUpright); !errors.Is(err, ErrFrameSize) {
		t.Errorf("small buffer: %v", err)
	}
	if err := Pack(make([]byte, SurfaceBytes), landscape(), domain.Rotation(45)); !errors.Is(err, domain.ErrInvalidSetting) {
		t.Errorf("bad rotation: %v", err)
	}
}

func TestMessages(t *testing.T) {
	t.Parallel()
	init := encodeInit(0x01020304)
	if len(init) != clientMessage || init[0] != msgCustomInitialize || binary.LittleEndian.Uint32(init[offKey:]) != 0x01020304 || init[offFormat] != formatRGB565 ||
		binary.LittleEndian.Uint16(init[offWidth:]) != SurfaceWidth || binary.LittleEndian.Uint16(init[offHeight:]) != SurfaceHeight {
		t.Errorf("init % x", init)
	}
	if u := encodeUpdateAll(); u[0] != msgUpdate || binary.LittleEndian.Uint32(u[offUpdateKind:]) != updateAll {
		t.Errorf("update % x", u)
	}
	if m := encodeTerminate(); m[0] != msgTerminate {
		t.Errorf("terminate % x", m)
	}
}

func reply(key int32, size uint64) []byte {
	b := make([]byte, serverMessage)
	binary.LittleEndian.PutUint32(b[offShmKey:], uint32(key))
	binary.LittleEndian.PutUint64(b[offShmSize:], size)
	return b
}

func TestInitReplyIsDistrusted(t *testing.T) {
	t.Parallel()
	// The size the probe measured on the tablet.
	key, size, err := decodeInitReply(reply(7, 6998400))
	if err != nil || key != 7 || size != 6998400 {
		t.Errorf("good reply: %d %d %v", key, size, err)
	}
	for _, bad := range [][]byte{reply(7, SurfaceBytes-1), reply(7, MaxSurfaceBytes+1), make([]byte, offShmSizeEnd-1)} {
		if _, _, err := decodeInitReply(bad); !errors.Is(err, ErrReply) {
			t.Errorf("accepted % x", bad)
		}
	}
}

func input(kind uint32, x, y int32) []byte {
	b := make([]byte, serverMessage)
	b[0] = msgUserInput
	binary.LittleEndian.PutUint32(b[offInputType:], kind)
	binary.LittleEndian.PutUint32(b[offInputX:], uint32(x))
	binary.LittleEndian.PutUint32(b[offInputY:], uint32(y))
	return b
}

func TestDecodeTap(t *testing.T) {
	t.Parallel()
	for _, kind := range []uint32{touchRelease, penRelease} {
		if x, y, ok := decodeTap(input(kind, 100, 91)); !ok || x != 100 || y != 91 {
			t.Errorf("kind %#x: %d %d %v", kind, x, y, ok)
		}
	}
	notTaps := [][]byte{input(0x10, 1, 1), input(touchRelease, 1, 1)[:inputEnd-1], reply(1, SurfaceBytes)}
	for _, b := range notTaps {
		if _, _, ok := decodeTap(b); ok {
			t.Errorf("tap from % x", b)
		}
	}
}

func state(kind byte, reason, code uint32) []byte {
	b := make([]byte, serverMessage)
	b[0] = kind
	binary.LittleEndian.PutUint32(b[offStateReason:], reason)
	binary.LittleEndian.PutUint32(b[offStateRot:], code)
	return b
}

func TestDecodeRotation(t *testing.T) {
	t.Parallel()
	for _, kind := range []byte{msgDeviceStateInit, msgDeviceStateChanged} {
		if code, ok := decodeRotation(state(kind, reasonRotation, 2)); !ok || code != 2 {
			t.Errorf("type %d: %d %v", kind, code, ok)
		}
	}
	notRotations := [][]byte{
		state(msgDeviceStateChanged, reasonRotation+1, 2),
		state(msgDeviceStateChanged, reasonRotation, 2)[:stateEnd-1],
		input(touchRelease, 1, 1),
	}
	for _, b := range notRotations {
		if _, ok := decodeRotation(b); ok {
			t.Errorf("rotation from % x", b)
		}
	}
}
