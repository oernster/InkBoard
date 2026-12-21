package layout

import (
	"image"

	"remarkablepro-display/internal/domain"
)

// Landscape is the layout of LAYOUT-MOCKUP.svg: 2160 by 1620, the weather in
// a left-hand column and the air quality, warning, headlines and footer in a
// right-hand one (FR-030).
var Landscape = landscape()

func landscape() Geometry {
	const (
		width, height = 2160, 1620
		storyBarTop   = 1420
	)
	g := Geometry{
		Layout: domain.LayoutLandscape, Width: width, Height: height,
		Header:   rect(24, 24, 1276, 150),
		Current:  rect(24, 194, 1276, 426),
		Chart:    rect(24, 640, 1276, 560),
		Forecast: rect(24, 1220, 1276, 376),
		Air:      rect(1324, 24, 812, 360),
		Warning:  rect(1324, 404, 812, 110),
		News:     rect(1324, 534, 812, 920),
		Footer:   rect(1324, 1474, 812, 122),
		AirSpots: AirSpots{Face: image.Pt(156, 146), BandY: 326, Cols: [2]int{436, 666}, Rows: [2]int{116, 266}},

		NewsColumns: 1,
		choice:      choiceGrid{columns: 2, w: 1000, h: 190, colGap: 40, rowGap: 40},
	}
	g.NewsWithoutWarning = image.Rect(g.News.Min.X, g.Warning.Min.Y, g.News.Max.X, g.News.Max.Y)
	g.menuButtons()

	g.StoryBody = image.Rect(storyMargin, storyBodyTop, width-storyMargin, storyBarTop-storyGap)
	g.StoryBack = rect(storyMargin/2, storyBarTop, storyBackW, storyBarH)
	g.StoryNext = rect(width-storyMargin/2-storyTurnW, storyBarTop, storyTurnW, storyBarH)
	g.StoryPrev = rect(g.StoryNext.Min.X-storyGap-storyTurnW, storyBarTop, storyTurnW, storyBarH)
	g.StoryPageCount = image.Rect(g.StoryBack.Max.X, storyBarTop, g.StoryPrev.Min.X, storyBarTop+storyBarH)
	return g
}
