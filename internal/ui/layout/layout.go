// Package layout is the only home for panel geometry (invariant I-4). A
// Geometry holds every rectangle of one layout: Landscape is the one on
// the landscape drawing, Portrait the one on the portrait drawing (FR-044), both
// approved. The menu, choice and story screens are the shared
// ones (remarkablepro-common's screens), whose geometry a Geometry embeds.
package layout

import (
	"image"
	"math"

	"remarkablepro-common/ui/screens"
)

// Panel geometry shared by every panel: the shared screens' corner and
// padding, with the dashboard's own border.
const (
	Border = 4
	Radius = screens.Radius
	Pad    = screens.Pad
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// The menu's buttons, top to bottom (FR-033): their places in Menu.
const (
	MenuBack = iota
	MenuFeeds
	MenuUnits
	MenuAbout
	MenuLicence
	MenuClose
	// MenuButtons is how many buttons the menu has.
	MenuButtons
)

// The banner across the top of a dashboard frame (FR-048): the app's name
// and its subtitle, as About shows them, on their baselines. The panels
// are drawn beneath it, scaled so the whole layout fits what is left.
const (
	BannerH          = 150
	BannerTitleY     = 76
	BannerSubtitleY  = 132
	BannerTitlePx    = screens.ChoiceTitlePx
	BannerSubtitlePx = 44
)

// menuControlW is the menu button's width at the footer's right end.
const menuControlW = 96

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
	screens.Geometry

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
	// Every rectangle above is in the panels' own units. They are drawn
	// beneath the banner at Scale, their top-left corner at Origin on the
	// screen (FR-048).
	Scale  float64
	Origin image.Point
}

// finish fills in what follows from the panels: the headline panel without a
// warning and the menu control.
func (g *Geometry) finish() {
	g.NewsWithoutWarning = image.Rect(g.News.Min.X, g.Warning.Min.Y, g.News.Max.X, g.News.Max.Y)
	g.MenuControl = rect(g.Footer.Max.X-menuControlW, g.Footer.Min.Y, menuControlW, g.Footer.Dy())
	g.Scale = float64(g.Height-BannerH) / float64(g.Height)
	g.Origin = image.Pt(int(math.Round(float64(g.Width)*(1-g.Scale)/2)), BannerH)
}

// Panels is where a point on the screen falls among the panels, in their
// own units: taps are read against the panels through it. A point on the
// banner falls above them.
func (g Geometry) Panels(p image.Point) image.Point {
	at := func(v, origin int) int { return int(math.Floor(float64(v-origin) / g.Scale)) }
	return image.Pt(at(p.X, g.Origin.X), at(p.Y, g.Origin.Y))
}

// OnScreen is where a point among the panels lands on the screen: the
// inverse of Panels.
func (g Geometry) OnScreen(p image.Point) image.Point {
	at := func(v, origin int) int { return origin + int(math.Round(float64(v)*g.Scale)) }
	return image.Pt(at(p.X, g.Origin.X), at(p.Y, g.Origin.Y))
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
// MinReadingPx high, the size found comfortable at the viewing position (NFR-LEGIBLE-001).
// The menu, choice and story sizes are the shared screens'.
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
	// ScalePx is the chart's scales and keys, bold: the largest at which
	// the keys keep apart and "-40°C" clears the border in portrait
	// (FR-013 amendment 5).
	ScalePx = 28
	// HourPx is the chart's hour labels and the "Time" beside them:
	// smaller than the scales, so more hours fit (FR-013 amendment 5).
	HourPx    = 21
	DayNamePx = 52
	DayTempPx = 52
	// DayTempMinPx is the least a forecast temperature shrinks to, with
	// its unit, to fit its column (FR-015 amendment 1): the size of the
	// readings' own unit marks.
	DayTempMinPx = ReadingUnitPx
	AirValuePx   = 64
	AirLabelPx   = 32
	AirBandPx    = 52
	WarningPx    = 42
	HeadlinePx   = 52
	SummaryPx    = 30
	UpdatedPx    = 52
	CreditsPx    = 20
	// SourceNamePx is a panel's source on its border.
	SourceNamePx = SummaryPx
	FaultTitlePx = 64
	FaultTextPx  = 40
)
