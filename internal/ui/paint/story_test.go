package paint

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"remarkablepro-common/testkit"
	"strings"
	"testing"

	"remarkablepro-display/internal/ui/layout"

	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/screens"
)

// sampleStory is neutral made-up text, long enough for several pages.
func sampleStory(paragraphs int) story.View {
	var ps []story.Block
	for i := range paragraphs {
		ps = append(ps, story.Block{Text: fmt.Sprintf("Paragraph %d of the sample story. %s", i+1,
			strings.Repeat("The quick brown fox jumps over the lazy dog near the riverbank. ", 3))})
	}
	return story.View{
		Title:     "A sample story with a title long enough to need a second line on the story page of the dashboard",
		Published: "09:00, Monday 21 December 2026",
		Body:      ps,
	}
}

func TestStoryPagesMatchGolden(t *testing.T) {
	t.Parallel()
	p := painter(t)
	long := sampleStory(12)
	if n := p.StoryPages(long); n < 3 {
		t.Fatalf("the sample story fills %d pages; the goldens need at least three", n)
	}
	testkit.Golden(t, "story-first", p.Story(long, 0))
	testkit.Golden(t, "story-middle", p.Story(long, 1))
	testkit.Golden(t, "story-last", p.Story(long, p.StoryPages(long)-1))
	short := sampleStory(1)
	short.Note = story.NoFullText + "the page holds no article text"
	testkit.Golden(t, "story-summary", p.Story(short, 0))
}

// samplePicture is a made-up picture: a colour gradient with a dark frame,
// landscape shaped like most measured BBC pictures.
func samplePicture() *image.RGBA {
	const w, h, frame = 976, 549, 12
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{uint8(x * 0xff / w), uint8(y * 0xff / h), 0x90, 0xff}
			if x < frame || y < frame || x >= w-frame || y >= h-frame {
				c = color.RGBA{0x20, 0x20, 0x20, 0xff}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// TestStoryWithAPictureMatchesGolden draws a story opening with a picture
// and its caption, under a headline long enough to need a third line in
// portrait; each golden was inspected by eye before it was accepted.
func TestStoryWithAPictureMatchesGolden(t *testing.T) {
	t.Parallel()
	v := sampleStory(3)
	v.Title = "A sample story whose headline runs long enough to need a third line when the tablet is held upright"
	v.Body = append([]story.Block{
		{Picture: samplePicture(), Caption: "A sample caption describing the picture above it"},
		{Text: "Take a look at the picture above."},
	}, v.Body...)
	testkit.Golden(t, "story-picture", painter(t).Story(v, 0))
	testkit.Golden(t, "portrait-story-picture", painterIn(t, layout.Portrait).Story(v, 0))
}

func TestStoryPageIsHeldInsideTheStory(t *testing.T) {
	t.Parallel()
	p := painter(t)
	v := sampleStory(12)
	last := p.StoryPages(v) - 1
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
			{g.StoryBack.Dx(), StoryBackLabel, screens.StoryButtonPx, true},
			{g.StoryPrev.Dx(), screens.PrevLabel, screens.StoryButtonPx, true},
			{g.StoryNext.Dx(), screens.NextLabel, screens.StoryButtonPx, true},
			{g.StoryPageCount.Dx(), screens.PageCountSample, screens.StoryPx, false},
		} {
			if w := c.TextWidth(b.label, b.size, b.bold); w >= b.width {
				t.Errorf("%s: %q is %d wide in a space %d wide", g.Layout, b.label, w, b.width)
			}
		}
	}
}
