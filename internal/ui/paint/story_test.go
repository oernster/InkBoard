package paint

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/ui/layout"
)

// sampleStory is neutral made-up text, long enough for several pages.
func sampleStory(paragraphs int) application.StoryView {
	var ps []string
	for i := range paragraphs {
		ps = append(ps, fmt.Sprintf("Paragraph %d of the sample story. %s", i+1,
			strings.Repeat("The quick brown fox jumps over the lazy dog near the riverbank. ", 3)))
	}
	return application.StoryView{
		Title:      "A sample story with a title long enough to need a second line on the story page of the dashboard",
		Published:  "09:00, Monday 21 December 2026",
		Paragraphs: ps,
	}
}

func TestStoryPagesMatchGolden(t *testing.T) {
	t.Parallel()
	p := painter(t)
	long := sampleStory(12)
	if n := len(p.StoryPages(long)); n < 3 {
		t.Fatalf("the sample story fills %d pages; the goldens need at least three", n)
	}
	golden(t, "story-first", p.Story(long, 0))
	golden(t, "story-middle", p.Story(long, 1))
	golden(t, "story-last", p.Story(long, len(p.StoryPages(long))-1))
	short := sampleStory(1)
	short.Note = application.NoFullText + "the page holds no article text"
	golden(t, "story-summary", p.Story(short, 0))
}

func TestStoryPageIsHeldInsideTheStory(t *testing.T) {
	t.Parallel()
	p := painter(t)
	v := sampleStory(12)
	last := len(p.StoryPages(v)) - 1
	if !bytes.Equal(p.Story(v, -1).Pix, p.Story(v, 0).Pix) {
		t.Error("page -1 was not drawn as the first page")
	}
	if !bytes.Equal(p.Story(v, last+5).Pix, p.Story(v, last).Pix) {
		t.Error("a page past the end was not drawn as the last page")
	}
	if bytes.Equal(p.Story(v, 0).Pix, p.Story(v, 1).Pix) {
		t.Error("the first two pages are the same picture")
	}
}

func TestStoryButtonsAndPageCountFit(t *testing.T) {
	t.Parallel()
	for _, g := range layouts {
		c := painterIn(t, g).newFrame()
		for _, b := range []struct {
			width int
			label string
			size  int
			bold  bool
		}{
			{g.StoryBack.Dx(), StoryBackLabel, layout.StoryButtonPx, true},
			{g.StoryPrev.Dx(), StoryPrevLabel, layout.StoryButtonPx, true},
			{g.StoryNext.Dx(), StoryNextLabel, layout.StoryButtonPx, true},
			{g.StoryPageCount.Dx(), PageCountSample, layout.StoryPx, false},
		} {
			if w := c.textWidth(b.label, b.size, b.bold); w >= b.width {
				t.Errorf("%s: %q is %d wide in a space %d wide", g.Layout, b.label, w, b.width)
			}
		}
	}
}
