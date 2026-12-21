package layout

import (
	"image"
	"testing"

	"remarkablepro-display/internal/domain"
)

var layouts = map[string]Geometry{"landscape": Landscape, "portrait": Portrait}

// apart reports every pair of rectangles that overlap or leave the frame.
func apart(t *testing.T, name string, g Geometry, rs map[string]image.Rectangle) {
	t.Helper()
	frame := image.Rect(0, 0, g.Width, g.Height)
	for a, r := range rs {
		if !r.In(frame) || r.Empty() {
			t.Errorf("%s: %s %v is empty or leaves the %v frame", name, a, r, frame)
		}
		for b, s := range rs {
			if a < b && r.Overlaps(s) {
				t.Errorf("%s: %s %v overlaps %s %v", name, a, r, b, s)
			}
		}
	}
}

func TestPanelsFitTheFrameWithoutOverlapping(t *testing.T) {
	t.Parallel()
	for name, g := range layouts {
		apart(t, name, g, map[string]image.Rectangle{
			"header": g.Header, "current": g.Current, "chart": g.Chart, "forecast": g.Forecast,
			"air": g.Air, "warning": g.Warning, "news": g.News, "footer": g.Footer,
		})
		apart(t, name, g, map[string]image.Rectangle{"news without warning": g.NewsWithoutWarning, "footer": g.Footer, "air": g.Air, "forecast": g.Forecast})
		if !g.MenuControl.In(g.Footer) {
			t.Errorf("%s: menu control %v outside the footer %v", name, g.MenuControl, g.Footer)
		}
	}
}

func TestMenuAndStoryButtonsFitWithoutOverlapping(t *testing.T) {
	t.Parallel()
	for name, g := range layouts {
		apart(t, name, g, map[string]image.Rectangle{
			"feeds": g.MenuFeeds, "close": g.MenuClose, "back": g.MenuBack,
		})
		apart(t, name, g, map[string]image.Rectangle{
			"body": g.StoryBody, "back": g.StoryBack, "previous": g.StoryPrev, "next": g.StoryNext, "count": g.StoryPageCount,
		})
	}
}

func TestChoiceButtonsFitWithoutOverlapping(t *testing.T) {
	t.Parallel()
	for name, g := range layouts {
		bs := g.ChoiceButtons(ChoiceSlots + 1)
		if len(bs) != ChoiceSlots+1 {
			t.Fatalf("%s: %d buttons for more than a screen holds, want %d", name, len(bs), ChoiceSlots+1)
		}
		rs := map[string]image.Rectangle{}
		for i, b := range bs {
			rs[string(rune('a'+i))] = b
		}
		apart(t, name, g, rs)
	}
}

// TestPortraitFillsItsHeadlinePanel is FR-045's acceptance: eight headlines
// with no warning shown, six with one, each block tall enough for its title
// and two lines of description.
func TestPortraitFillsItsHeadlinePanel(t *testing.T) {
	t.Parallel()
	g := Portrait
	for _, c := range []struct {
		warning bool
		want    int
	}{{false, 8}, {true, 6}} {
		panel := g.NewsPanel(c.warning)
		blocks := g.HeadlineBlocks(panel, domain.MaxHeadlines)
		if len(blocks) != c.want {
			t.Errorf("warning %v: %d headlines, want %d", c.warning, len(blocks), c.want)
		}
		for i, b := range blocks {
			if b.Dy() < HeadlineFullBlock || !b.In(panel) {
				t.Errorf("warning %v: block %d %v is shorter than %d or leaves the panel", c.warning, i, b, HeadlineFullBlock)
			}
			for _, o := range blocks[i+1:] {
				if b.Overlaps(o) {
					t.Errorf("blocks %v and %v overlap", b, o)
				}
			}
		}
		if blocks[1].Min.X != blocks[0].Min.X || blocks[len(blocks)-1].Min.X == blocks[0].Min.X {
			t.Errorf("warning %v: headlines must fill the left column first, then the right", c.warning)
		}
	}
}

func TestLandscapeShowsEveryHeadlineAskedFor(t *testing.T) {
	t.Parallel()
	g := Landscape
	for n := domain.MinHeadlines; n <= domain.MaxHeadlines; n++ {
		if got := len(g.HeadlineBlocks(g.NewsPanel(true), n)); got != n {
			t.Errorf("%d asked, %d blocks", n, got)
		}
	}
	if g.HeadlineBlocks(g.News, 0) != nil {
		t.Error("no headlines must give no blocks")
	}
	if Portrait.HeadlineBlocks(image.Rect(0, 0, g.Width, 2*Pad), 1) != nil {
		t.Error("a panel too short for one headline must give no blocks")
	}
}

// The tablet turns one fixed surface; each layout is that surface one way
// round, which is what lets a turn swap between them.
func TestTheLayoutsAreOneSurfaceTurned(t *testing.T) {
	t.Parallel()
	if Portrait.Layout != domain.LayoutPortrait || Landscape.Layout != domain.LayoutLandscape {
		t.Error("each geometry must name its own layout")
	}
	if Portrait.Width != Landscape.Height || Portrait.Height != Landscape.Width {
		t.Error("portrait must be landscape's surface turned a quarter")
	}
}
