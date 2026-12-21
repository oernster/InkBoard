// Package layout is the only home for panel geometry (invariant I-4). The
// rectangles are those of LAYOUT-MOCKUP.svg, which the owner approved.
package layout

import "image"

// Frame size: the landscape picture, the same size as the qtfb surface the
// app asks for (FR-030).
const (
	Width  = 2160
	Height = 1620
)

// Panel geometry shared by every panel.
const (
	Border = 4
	Radius = 18
	Pad    = 28
)

func rect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

// Panels, left column then right column.
var (
	Header   = rect(24, 24, 1276, 150)
	Current  = rect(24, 194, 1276, 426)
	Chart    = rect(24, 640, 1276, 560)
	Forecast = rect(24, 1220, 1276, 376)
	Air      = rect(1324, 24, 812, 360)
	Warning  = rect(1324, 404, 812, 110)
	News     = rect(1324, 534, 812, 920)
	Footer   = rect(1324, 1474, 812, 122)
)

// NewsWithoutWarning is the headline panel when no warning is shown; it takes
// the warning's place.
var NewsWithoutWarning = image.Rect(News.Min.X, Warning.Min.Y, News.Max.X, News.Max.Y)

// NewsPanel is the headline panel: the warning's place is added to it when no
// warning is shown.
func NewsPanel(warningShown bool) image.Rectangle {
	if warningShown {
		return News
	}
	return NewsWithoutWarning
}

// HeadlineBlocks divides a headline panel into n equal blocks, top to bottom:
// the painter draws headline i in block i and a tap in block i opens it
// (FR-034). n below one gives none.
func HeadlineBlocks(panel image.Rectangle, n int) []image.Rectangle {
	if n < 1 {
		return nil
	}
	inner := panel.Inset(Pad)
	h := inner.Dy() / n
	out := make([]image.Rectangle, n)
	for i := range out {
		out[i] = rect(inner.Min.X, inner.Min.Y+i*h, inner.Dx(), h)
	}
	return out
}

// The story page (FR-034 to FR-036): title and time at the top, the text in
// the middle, a row of buttons along the bottom.
const (
	// Baselines of the title's first line, the published time and the note.
	StoryTitleY = 110
	StoryMetaY  = 270
	StoryNoteY  = 325

	storyMargin  = 80
	storyBodyTop = 350
	storyBarTop  = 1420
	storyBarH    = 160
	storyGap     = 20
	storyBackW   = 880
	storyTurnW   = 380
)

// Story page areas.
var (
	StoryBody = image.Rect(storyMargin, storyBodyTop, Width-storyMargin, storyBarTop-storyGap)
	StoryBack = rect(storyMargin/2, storyBarTop, storyBackW, storyBarH)
	StoryNext = rect(Width-storyMargin/2-storyTurnW, storyBarTop, storyTurnW, storyBarH)
	StoryPrev = rect(StoryNext.Min.X-storyGap-storyTurnW, storyBarTop, storyTurnW, storyBarH)
	// StoryPageCount holds "Page n of m", between Back and Previous.
	StoryPageCount = image.Rect(StoryBack.Max.X, storyBarTop, StoryPrev.Min.X, storyBarTop+storyBarH)
)

// MenuControl is the menu button in the footer's right-hand corner; the menu
// turns the screen (FR-031) or closes the dashboard (FR-032).
var MenuControl = rect(2040, 1474, 96, 122)

// The menu screen: four wide buttons stacked in the middle of the frame.
const (
	menuButtons   = 4
	menuButtonW   = 1100
	menuButtonH   = 240
	menuButtonGap = 90
)

// stack is n buttons of one size stacked in the middle of the frame, top to
// bottom.
func stack(n, w, h, gap int) []image.Rectangle {
	left, top := (Width-w)/2, (Height-(n*h+(n-1)*gap))/2
	out := make([]image.Rectangle, n)
	for i := range out {
		out[i] = rect(left, top+i*(h+gap), w, h)
	}
	return out
}

var menuStack = stack(menuButtons, menuButtonW, menuButtonH, menuButtonGap)

// The menu's buttons, top to bottom.
var (
	MenuTurn  = menuStack[0]
	MenuFeeds = menuStack[1]
	MenuClose = menuStack[2]
	MenuBack  = menuStack[3]
)

// A choice screen (FR-040): a title, then a grid of choices filled row by
// row, then Back centred beneath them. The category list and each category's
// feed list use it.
const (
	ChoiceTitleY   = 130
	choiceColumns  = 2
	choiceRows     = 4
	choiceW        = 1000
	choiceH        = 190
	choiceColGap   = 40
	choiceRowGap   = 40
	choiceGridTop  = 200
	choiceBackDrop = 80
	// ChoiceSlots is how many choices one screen holds, Back aside.
	ChoiceSlots = choiceColumns * choiceRows
)

// ChoiceButtons are the rectangles of n choices, at most ChoiceSlots, then
// Back last.
func ChoiceButtons(n int) []image.Rectangle {
	n = min(n, ChoiceSlots)
	left := (Width - (choiceColumns*choiceW + (choiceColumns-1)*choiceColGap)) / 2
	out := make([]image.Rectangle, n+1)
	for i := range n {
		col, row := i%choiceColumns, i/choiceColumns
		out[i] = rect(left+col*(choiceW+choiceColGap), choiceGridTop+row*(choiceH+choiceRowGap), choiceW, choiceH)
	}
	gridBottom := choiceGridTop + choiceRows*choiceH + (choiceRows-1)*choiceRowGap
	out[n] = rect((Width-choiceW)/2, gridBottom+choiceBackDrop, choiceW, choiceH)
	return out
}

// Text sizes in pixels. Readings and headline titles are at least
// MinReadingPx high, the size the owner found comfortable (NFR-LEGIBLE-001).
const (
	MinReadingPx  = 52
	DatePx        = 66
	SunTimePx     = 44
	TemperaturePx = 300
	UnitPx        = 90
	ReadingPx     = 64
	ReadingUnitPx = 36
	ConditionPx   = 52
	MaxMinPx      = 52
	BadgePx       = 30
	PlacePx       = 36
	AxisPx        = 30
	DayNamePx     = 52
	DayTempPx     = 52
	AirValuePx    = 64
	AirLabelPx    = 32
	AirBandPx     = 52
	WarningPx     = 42
	HeadlinePx    = 52
	SummaryPx     = 30
	UpdatedPx     = 52
	CreditsPx     = 20
	FaultTitlePx  = 64
	FaultTextPx   = 40
	MenuPx        = 80
	ChoicePx      = 64
	ChoiceTitlePx = 66
	StoryTitlePx  = 66
	StoryMetaPx   = 40
	StoryPx       = 52
	StoryButtonPx = 64
)
