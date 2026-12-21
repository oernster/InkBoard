package paint

import (
	"fmt"
	"image"
	"math"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
	"remarkablepro-display/internal/ui/theme"
)

// Wording of the story page's buttons and page count (FR-035, FR-036).
const (
	StoryBackLabel = "Back to the dashboard"
	StoryPrevLabel = "Previous"
	StoryNextLabel = "Next"
	pageCountForm  = "Page %d of %d"
	// PageCountSample is the page count at its widest that a story can reach.
	PageCountSample = "Page 88 of 88"
)

// Story page drawing.
const (
	storyTitleLines = 2
	storyLineGap    = 1.3
	storyButtonDrop = 22
	storyEdgeWidth  = 6
)

// storyFits measures a line of story text.
func (c canvas) storyFits() func(string) bool {
	return c.fits(layout.StoryBody.Dx(), layout.StoryPx, false)
}

// storyLineH is the distance between two lines of story text.
func storyLineH() int { return int(math.Ceil(layout.StoryPx * storyLineGap)) }

// StoryPages splits a story's text into the pages the story page shows.
func (p *Painter) StoryPages(v application.StoryView) [][]string {
	perPage := layout.StoryBody.Dy() / storyLineH()
	return domain.PageLines(v.Paragraphs, p.newFrame().storyFits(), perPage)
}

// Story draws one page of a story: page counts from zero and is held inside
// the story's pages. Previous and Next appear only where there is a page to
// go to.
func (p *Painter) Story(v application.StoryView, page int) *image.RGBA {
	c := p.newFrame()
	pages := p.StoryPages(v)
	page = max(0, min(page, len(pages)-1))

	width := layout.Width - 2*layout.StoryBody.Min.X
	titleLineH := int(math.Ceil(layout.StoryTitlePx * storyLineGap))
	for i, line := range domain.WrapWords(v.Title, c.fits(width, layout.StoryTitlePx, true), storyTitleLines) {
		c.text(line, layout.StoryBody.Min.X, layout.StoryTitleY+i*titleLineH, layout.StoryTitlePx, true, theme.Black, Start)
	}
	c.text(v.Published, layout.StoryBody.Min.X, layout.StoryMetaY, layout.StoryMetaPx, false, theme.Black, Start)
	note := domain.FitWords(v.Note, c.fits(width, layout.StoryMetaPx, false))
	c.text(note, layout.StoryBody.Min.X, layout.StoryNoteY, layout.StoryMetaPx, false, theme.Stale, Start)

	for i, line := range pages[page] {
		y := layout.StoryBody.Min.Y + layout.StoryPx + i*storyLineH()
		c.text(line, layout.StoryBody.Min.X, y, layout.StoryPx, false, theme.Black, Start)
	}

	c.storyButton(layout.StoryBack, StoryBackLabel)
	if page > 0 {
		c.storyButton(layout.StoryPrev, StoryPrevLabel)
	}
	if page < len(pages)-1 {
		c.storyButton(layout.StoryNext, StoryNextLabel)
	}
	if len(pages) > 1 {
		r := layout.StoryPageCount
		c.text(fmt.Sprintf(pageCountForm, page+1, len(pages)), r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+storyButtonDrop, layout.StoryPx, false, theme.Black, Middle)
	}
	return c.img
}

func (c canvas) storyButton(r image.Rectangle, label string) {
	c.panel(r, layout.Radius, storyEdgeWidth, nil, theme.Black)
	c.text(label, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+storyButtonDrop, layout.StoryButtonPx, true, theme.Black, Middle)
}
