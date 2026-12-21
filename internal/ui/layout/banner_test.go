package layout

import (
	"image"
	"testing"
)

// TestPanelsUndoesOnScreen maps every panel's corners to the screen and
// back in both layouts: each comes back to within a pixel of where it
// started, so a tap is read against the panel it lands on (FR-048).
func TestPanelsUndoesOnScreen(t *testing.T) {
	for _, g := range []Geometry{Landscape, Portrait} {
		for _, r := range []image.Rectangle{g.Header, g.Current, g.Chart, g.Forecast, g.Air, g.Warning, g.News, g.Footer, g.MenuControl} {
			for _, p := range []image.Point{r.Min, r.Max.Sub(image.Pt(1, 1))} {
				back := g.Panels(g.OnScreen(p))
				if d := back.Sub(p); d.X*d.X > 1 || d.Y*d.Y > 1 {
					t.Errorf("%s: %v came back as %v", g.Layout, p, back)
				}
			}
		}
	}
}

// TestTheBannerSitsAboveThePanels checks, in both layouts, that the panels
// drawn at the layout's scale start below the banner and fit the screen.
func TestTheBannerSitsAboveThePanels(t *testing.T) {
	for _, g := range []Geometry{Landscape, Portrait} {
		top := g.OnScreen(image.Pt(0, 0))
		end := g.OnScreen(image.Pt(g.Width, g.Height))
		if top.Y < BannerH {
			t.Errorf("%s: the panels start at %d, inside the banner ending %d", g.Layout, top.Y, BannerH)
		}
		if top.X < 0 || end.X > g.Width || end.Y > g.Height {
			t.Errorf("%s: the panels span %v to %v, off a %dx%d screen", g.Layout, top, end, g.Width, g.Height)
		}
		if at := g.Panels(image.Pt(g.Width/2, BannerH/2)); at.Y >= 0 {
			t.Errorf("%s: a tap on the banner falls among the panels at %v", g.Layout, at)
		}
	}
}
