package qtfb

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Message layout: clients send 24 bytes, the server sends 32.
const (
	clientMessage = 24
	serverMessage = 32

	msgUpdate = 1
	// Custom initialize names the surface's width and height, so the app can
	// ask for a landscape surface (AppLoad 0.6.0 CustomInitMessageContents).
	msgCustomInitialize = 2
	msgTerminate        = 3
	msgUserInput        = 4
	// AppLoad 0.6.0 reports the window's rotation on connecting (init) and
	// whenever it changes, for an app whose manifest sets supportsRotation.
	msgDeviceStateChanged = 7
	msgDeviceStateInit    = 8
	reasonRotation        = 0

	updateAll    = 0
	formatRGB565 = 3

	// Input types that end a touch or a pen stroke.
	touchRelease = 0x11
	penRelease   = 0x21

	// MaxSurfaceBytes caps the shared memory the server may ask us to map;
	// anything larger than a few surfaces is refused rather than trusted.
	MaxSurfaceBytes = 4 * SurfaceBytes
)

// Byte offsets inside messages.
const (
	offKey, offFormat           = 4, 8
	offWidth, offHeight         = 10, 12
	offUpdateKind               = 4
	offShmKey, offShmKeyEnd     = 8, 12
	offShmSize, offShmSizeEnd   = 16, 24
	offInputType, offInputDevID = 8, 12
	offInputX, offInputY        = 16, 20
	inputEnd                    = 28
	offStateReason, offStateRot = 8, 12
	stateEnd                    = 16
)

// ErrReply reports an init reply that cannot be trusted.
var ErrReply = errors.New("qtfb: unusable reply")

// encodeInit asks for an RGB565 surface of the frame's own landscape size.
func encodeInit(key int32) []byte {
	m := make([]byte, clientMessage)
	m[0] = msgCustomInitialize
	binary.LittleEndian.PutUint32(m[offKey:], uint32(key))
	m[offFormat] = formatRGB565
	binary.LittleEndian.PutUint16(m[offWidth:], SurfaceWidth)
	binary.LittleEndian.PutUint16(m[offHeight:], SurfaceHeight)
	return m
}

func encodeUpdateAll() []byte {
	m := make([]byte, clientMessage)
	m[0] = msgUpdate
	binary.LittleEndian.PutUint32(m[offUpdateKind:], updateAll)
	return m
}

func encodeTerminate() []byte {
	m := make([]byte, clientMessage)
	m[0] = msgTerminate
	return m
}

// decodeInitReply reads the shared-memory key and size, refusing a size
// smaller than the surface or larger than MaxSurfaceBytes.
func decodeInitReply(b []byte) (shmKey int32, size int, err error) {
	if len(b) < offShmSizeEnd {
		return 0, 0, fmt.Errorf("%w: %d bytes", ErrReply, len(b))
	}
	key := int32(binary.LittleEndian.Uint32(b[offShmKey:offShmKeyEnd]))
	raw := binary.LittleEndian.Uint64(b[offShmSize:offShmSizeEnd])
	if raw < SurfaceBytes || raw > MaxSurfaceBytes {
		return 0, 0, fmt.Errorf("%w: shared memory of %d bytes", ErrReply, raw)
	}
	return key, int(raw), nil
}

// decodeRotation reports AppLoad's rotation code from a device-state
// message: 0 upright, 1 a quarter turn left, 2 a quarter turn right, 3 half
// a turn. Any other message is not one.
func decodeRotation(b []byte) (code int, ok bool) {
	if len(b) < stateEnd || (b[0] != msgDeviceStateChanged && b[0] != msgDeviceStateInit) {
		return 0, false
	}
	if binary.LittleEndian.Uint32(b[offStateReason:offStateRot]) != reasonRotation {
		return 0, false
	}
	return int(int32(binary.LittleEndian.Uint32(b[offStateRot:stateEnd]))), true
}

// decodeTap reports the surface point of a touch or pen release; any other
// message is not a tap.
func decodeTap(b []byte) (x, y int, ok bool) {
	if len(b) < inputEnd || b[0] != msgUserInput {
		return 0, 0, false
	}
	kind := binary.LittleEndian.Uint32(b[offInputType:offInputDevID])
	if kind != touchRelease && kind != penRelease {
		return 0, 0, false
	}
	return int(int32(binary.LittleEndian.Uint32(b[offInputX:]))), int(int32(binary.LittleEndian.Uint32(b[offInputY:]))), true
}
