package paint

import (
	"image"

	"remarkablepro-display/internal/domain"

	"remarkablepro-common/ui/canvas"
)

// The launcher icon is the partly-cloudy symbol on a transparent ground. Its
// drawing spans these grid units, measured from the shapes in icons.go.
const (
	iconExtent  = 245.0
	iconCentreY = 35.0
	iconFill    = 0.9
)

// Icon draws the AppLoad launcher icon at size by size pixels.
func (p *Painter) Icon(size int) *image.RGBA {
	c := frame{Canvas: canvas.New(p.fonts, size, size), p: p}
	s := float64(size) * iconFill / iconExtent
	c.weather(domain.ConditionPartlyCloudy, true, float64(size)/2, float64(size)/2+iconCentreY*s, s)
	return c.Img
}
