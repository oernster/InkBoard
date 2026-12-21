package layout

import (
	"image"

	"remarkablepro-display/internal/domain"
)

// Portrait is the layout of PORTRAIT-MOCKUP.svg: 1620 by 2160, the panels
// stacked full width with the air quality beside the chart, then the
// headlines in two columns filling what is left (FR-044, FR-045).
var Portrait = portrait()

func portrait() Geometry {
	const (
		width, height = 1620, 2160
		margin        = 24
		storyBottom   = height - margin
	)
	g := Geometry{
		Layout: domain.LayoutPortrait, Width: width, Height: height,
		Header:   rect(24, 24, 1572, 150),
		Current:  rect(24, 194, 1572, 426),
		Chart:    rect(24, 640, 960, 400),
		Air:      rect(1004, 640, 592, 400),
		Forecast: rect(24, 1060, 1572, 290),
		Warning:  rect(24, 1370, 1572, 110),
		News:     rect(24, 1500, 1572, 494),
		Footer:   rect(24, 2014, 1572, 122),
		AirSpots: AirSpots{Face: image.Pt(150, 146), BandY: 326, Cols: [2]int{350, 510}, Rows: [2]int{116, 266}},

		NewsColumns:   2,
		HeadlineFloor: HeadlineFullBlock,
		choice:        choiceGrid{columns: 1, w: 1000, h: 160, rowGap: 30},
	}
	g.NewsWithoutWarning = image.Rect(g.News.Min.X, g.Warning.Min.Y, g.News.Max.X, g.News.Max.Y)
	g.menuButtons()

	// Back sits beneath Previous, the page count and Next, since the three
	// do not fit one row beside it at this width.
	g.StoryBack = rect((width-storyBackW)/2, storyBottom-storyBarH, storyBackW, storyBarH)
	turnTop := g.StoryBack.Min.Y - storyGap - storyBarH
	g.StoryPrev = rect(storyMargin/2, turnTop, storyTurnW, storyBarH)
	g.StoryNext = rect(width-storyMargin/2-storyTurnW, turnTop, storyTurnW, storyBarH)
	g.StoryPageCount = image.Rect(g.StoryPrev.Max.X, turnTop, g.StoryNext.Min.X, turnTop+storyBarH)
	g.StoryBody = image.Rect(storyMargin, storyBodyTop, width-storyMargin, turnTop-storyGap)
	return g
}
