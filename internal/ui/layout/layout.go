// Package layout is the only home for panel geometry (invariant I-4). A
// Geometry holds every rectangle of one layout: Landscape is the one on
// LAYOUT-MOCKUP.svg, Portrait the one on PORTRAIT-MOCKUP.svg (FR-044), both
// approved by the owner. The app draws in the layout its settings name.
package layout

import (
	"image"
	"math"

	"remarkablepro-display/internal/domain"
)

// Panel geometry shared by every panel.
const (
	Border = 4
	Radius = 18
	Pad    = 28
)

func rect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

// AirSpots are the places inside the air-quality panel, from its top-left
// corner: the face's centre, the band's baseline, the two value columns'
// centres and the two value rows' baselines.
type AirSpots struct {
	Face  image.Point
	BandY int
	Cols  [2]int
	Rows  [2]int
}

// Geometry is every rectangle of one layout, in frame pixels.
type Geometry struct {
	Layout        domain.Layout
	Width, Height int

	Header, Current, Chart, Forecast, Air, Warning, Footer image.Rectangle
	// News is the headline panel while a warning is shown;
	// NewsWithoutWarning takes the warning's place too.
	News, NewsWithoutWarning image.Rectangle
	// NewsColumns is how many columns the headlines fill, top to bottom then
	// left to right. HeadlineFloor is the least height a headline is given:
	// zero shows every headline asked for, however short its block.
	NewsColumns   int
	HeadlineFloor int
	AirSpots      AirSpots
	// MenuControl is the menu button in the footer's right-hand corner.
	MenuControl image.Rectangle

	// The menu's buttons, top to bottom (FR-033).
	MenuFeeds, MenuClose, MenuBack image.Rectangle

	// Story page areas (FR-034 to FR-036). StoryPageCount holds "Page n of
	// m", between Previous and Next or beside them.
	StoryBody, StoryBack, StoryPrev, StoryNext, StoryPageCount image.Rectangle

	choice choiceGrid
}

// choiceGrid is a choice screen's grid of buttons (FR-040).
type choiceGrid struct {
	columns, w, h, colGap, rowGap int
}

// NewsPanel is the headline panel: the warning's place is added to it when no
// warning is shown.
func (g Geometry) NewsPanel(warningShown bool) image.Rectangle {
	if warningShown {
		return g.News
	}
	return g.NewsWithoutWarning
}

// HeadlineBlocks divides a headline panel into blocks for up to n headlines:
// the painter draws headline i in block i and a tap in block i opens it
// (FR-034). Blocks fill each column top to bottom, then the next column. With
// a HeadlineFloor, only as many rows as keep every block that high are used
// (FR-045), so fewer than n blocks may come back. n below one gives none.
func (g Geometry) HeadlineBlocks(panel image.Rectangle, n int) []image.Rectangle {
	if n < 1 {
		return nil
	}
	inner := panel.Inset(Pad)
	rows := (n + g.NewsColumns - 1) / g.NewsColumns
	if g.HeadlineFloor > 0 {
		rows = min(rows, inner.Dy()/g.HeadlineFloor)
	}
	if rows < 1 {
		return nil
	}
	n = min(n, rows*g.NewsColumns)
	h := inner.Dy() / rows
	w := (inner.Dx() - (g.NewsColumns-1)*HeadlineColumnGap) / g.NewsColumns
	out := make([]image.Rectangle, n)
	for i := range out {
		col, row := i/rows, i%rows
		out[i] = rect(inner.Min.X+col*(w+HeadlineColumnGap), inner.Min.Y+row*h, w, h)
	}
	return out
}

// Story page text baselines, shared by both layouts: the title's first line,
// the published time and the note.
const (
	StoryTitleY = 110
	StoryMetaY  = 270
	StoryNoteY  = 325

	storyMargin  = 80
	storyBodyTop = 350
	storyBarH    = 160
	storyGap     = 20
	storyBackW   = 880
	storyTurnW   = 380
)

// The menu: buttons of one size stacked in the middle of the frame.
const (
	menuButtonW   = 1100
	menuButtonH   = 200
	menuButtonGap = 60
	// menuControlW is the menu button's width at the footer's right end.
	menuControlW = 96
)

// stack is n buttons of one size stacked in the middle of a frame, top to
// bottom.
func stack(width, height, n, w, h, gap int) []image.Rectangle {
	left, top := (width-w)/2, (height-(n*h+(n-1)*gap))/2
	out := make([]image.Rectangle, n)
	for i := range out {
		out[i] = rect(left, top+i*(h+gap), w, h)
	}
	return out
}

// menuButtons fills in the menu's three buttons and the corner control.
func (g *Geometry) menuButtons() {
	m := stack(g.Width, g.Height, menuButtonCount, menuButtonW, menuButtonH, menuButtonGap)
	g.MenuFeeds, g.MenuClose, g.MenuBack = m[0], m[1], m[2]
	g.MenuControl = rect(g.Footer.Max.X-menuControlW, g.Footer.Min.Y, menuControlW, g.Footer.Dy())
}

// menuButtonCount is the menu's three choices: feeds, close, back.
const menuButtonCount = 3

// A choice screen: a title, then the grid filled row by row, then Back
// centred beneath it.
const (
	ChoiceTitleY   = 130
	choiceGridTop  = 200
	choiceBackDrop = 80
	// ChoiceSlots is how many choices one screen holds, Back aside.
	ChoiceSlots = 8
)

// ChoiceButtons are the rectangles of n choices, at most ChoiceSlots, then
// Back last.
func (g Geometry) ChoiceButtons(n int) []image.Rectangle {
	c := g.choice
	n = min(n, ChoiceSlots)
	rows := ChoiceSlots / c.columns
	left := (g.Width - (c.columns*c.w + (c.columns-1)*c.colGap)) / 2
	out := make([]image.Rectangle, n+1)
	for i := range n {
		col, row := i%c.columns, i/c.columns
		out[i] = rect(left+col*(c.w+c.colGap), choiceGridTop+row*(c.h+c.rowGap), c.w, c.h)
	}
	gridBottom := choiceGridTop + rows*c.h + (rows-1)*c.rowGap
	out[n] = rect((g.Width-c.w)/2, gridBottom+choiceBackDrop, c.w, c.h)
	return out
}

// Headline blocks: a title, a gap, then up to HeadlineDescLines lines of
// description. LineSpacing is the distance between lines of running text as
// a multiple of the type size.
const (
	HeadlineDescGap   = 12
	HeadlineDescLines = 2
	HeadlineColumnGap = 2 * Pad
	LineSpacing       = 1.25
)

// SummaryLineH is the distance between two lines of a headline's description.
var SummaryLineH = int(math.Ceil(SummaryPx * LineSpacing))

// HeadlineFullBlock is the height of a headline with its title and every
// description line it may show: portrait gives no block less (FR-045).
var HeadlineFullBlock = HeadlinePx + HeadlineDescGap + HeadlineDescLines*SummaryLineH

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
