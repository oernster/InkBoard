// Package paint draws a DashboardView into an image in one layout's geometry. It places what
// the application formatted; it never formats a reading itself. The drawing
// itself is the shared canvas; the menu, choice and story screens are the
// shared screens.
package paint

import (
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkboard/internal/ui/layout"
)

// Painter draws frames in one layout's geometry. It parses the embedded fonts
// once and keeps the faces it has made.
type Painter struct {
	g       layout.Geometry
	fonts   *canvas.Fonts
	screens *screens.Painter
	name    string // the app's, for the Close button
}

// New parses the embedded fonts for a painter drawing in g, its menu's
// Close button naming the app called name. A failure is a build defect,
// since the font files are part of the binary.
func New(g layout.Geometry, name string) (*Painter, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	return &Painter{g: g, fonts: fonts, screens: screens.NewPainter(g.Geometry, fonts), name: name}, nil
}

// Geometry is the layout this painter draws in, which taps on its frames are
// read against.
func (p *Painter) Geometry() layout.Geometry { return p.g }

// frame is one dashboard frame being drawn: the shared canvas plus the
// painter whose geometry places it.
type frame struct {
	canvas.Canvas
	p *Painter
}

// newFrame starts a white frame the size of the painter's layout.
func (p *Painter) newFrame() frame {
	return frame{Canvas: canvas.NewWhite(p.fonts, p.g.Width, p.g.Height), p: p}
}

// Shared is where the shared screens' parts sit in this painter's layout.
func (p *Painter) Shared() screens.Geometry { return p.g.Geometry }
