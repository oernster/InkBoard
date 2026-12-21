// Package qtfb shows frames through AppLoad's qtfb window: a SOCK_SEQPACKET
// socket for messages and a shared-memory RGB565 surface for pixels. The
// wire format follows AppLoad 0.6.0's src/qtfb/common.h and was proved on a
// Paper Pro (firmware 3.29.1.0).
package qtfb

import (
	"errors"
	"image"

	"remarkablepro-display/internal/domain"
)

// The surface the app asks AppLoad for: landscape, the frame's own size, two
// bytes a pixel. AppLoad draws a surface upright in the tablet's interface
// (measured: a portrait surface showed as a portrait box on a landscape
// screen), so a landscape surface fills a landscape screen unturned.
const (
	SurfaceWidth  = 2160
	SurfaceHeight = 1620
	BytesPerPixel = 2
	SurfaceBytes  = SurfaceWidth * SurfaceHeight * BytesPerPixel
)

// ErrFrameSize reports a frame that is not the surface size or a buffer too
// small for the surface.
var ErrFrameSize = errors.New("frame does not match the qtfb surface")

// RGB565 bit layout.
const (
	redShift, greenShift = 11, 5
	redDrop, greenDrop   = 3, 2
	blueDrop             = 3
	byteBits             = 8
)

// Pack writes a frame into the surface as little-endian RGB565, upright or
// turned half a turn.
func Pack(dst []byte, src *image.RGBA, r domain.Rotation) error {
	b := src.Bounds()
	if b.Dx() != SurfaceWidth || b.Dy() != SurfaceHeight || len(dst) < SurfaceBytes {
		return ErrFrameSize
	}
	if r != domain.RotationUpright && r != domain.RotationHalf {
		return domain.ErrInvalidSetting
	}
	i := 0
	for py := 0; py < SurfaceHeight; py++ {
		for px := 0; px < SurfaceWidth; px++ {
			p := ToFrame(image.Pt(px, py), r)
			o := src.PixOffset(b.Min.X+p.X, b.Min.Y+p.Y)
			v := uint16(src.Pix[o]>>redDrop)<<redShift | uint16(src.Pix[o+1]>>greenDrop)<<greenShift | uint16(src.Pix[o+2]>>blueDrop)
			dst[i], dst[i+1] = byte(v), byte(v>>byteBits)
			i += BytesPerPixel
		}
	}
	return nil
}

// ToFrame turns a point on the surface into frame coordinates. Half a turn
// is its own inverse, so Pack uses it too.
func ToFrame(p image.Point, r domain.Rotation) image.Point {
	if r == domain.RotationHalf {
		return image.Pt(SurfaceWidth-1-p.X, SurfaceHeight-1-p.Y)
	}
	return p
}
