// Package paint draws a DashboardView into an image in one layout's geometry. It places what
// the application formatted; it never formats a reading itself. The drawing
// itself is the shared canvas; the menu, choice and story screens are the
// shared screens.
package paint

import (
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkboard/internal/ui/layout"
	"inkboard/internal/ui/theme"
)

// Painter draws frames in one layout's geometry. It parses the embedded fonts
// once and keeps the faces it has made.
type Painter struct {
	g       layout.Geometry
	fonts   *canvas.Fonts
	screens *screens.Painter
	about   screens.About // the app's name and subtitle, for the banner and Close
}

// New parses the embedded fonts for a painter drawing in g, its banner and
// its menu's Close button naming the app about describes. A failure is a
// build defect, since the font files are part of the binary.
func New(g layout.Geometry, about screens.About) (*Painter, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	return &Painter{g: g, fonts: fonts, screens: screens.NewPainter(g.Geometry, fonts), about: about}, nil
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

// newFrame starts a white frame the size of the painter's layout with the
// banner across its top; what is drawn on the frame lands beneath the
// banner at the layout's scale (FR-048).
func (p *Painter) newFrame() frame {
	c := canvas.NewWhite(p.fonts, p.g.Width, p.g.Height)
	title := screens.BannerLine{Text: p.about.Title, Y: layout.BannerTitleY, Px: layout.BannerTitlePx, Style: canvas.SansBold}
	subtitle := screens.BannerLine{Text: p.about.Subtitle, Y: layout.BannerSubtitleY, Px: layout.BannerSubtitlePx, Style: canvas.Sans}
	for _, l := range []screens.BannerLine{title, subtitle} {
		c.StyledText(l.Text, p.g.Width/2, l.Y, l.Px, l.Style, theme.Black, canvas.Middle)
	}
	// The logo sits at the top left, as tall as the banner's text, in line
	// with the panels' left edge (FR-048 amendment 1).
	if p.about.Mark != nil {
		c.Picture(p.about.Mark, screens.BannerLogo(c, p.about.Mark, p.g.OnScreen(p.g.Header.Min).X, title, subtitle))
	}
	return frame{Canvas: c.Within(p.g.Scale, p.g.Origin), p: p}
}

// Shared is where the shared screens' parts sit in this painter's layout.
func (p *Painter) Shared() screens.Geometry { return p.g.Geometry }
