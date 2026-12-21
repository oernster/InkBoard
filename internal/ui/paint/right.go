package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
	"remarkablepro-display/internal/ui/theme"

	"remarkablepro-common/domain/text"

	"remarkablepro-common/ui/canvas"
)

// Offsets inside the other panels, from each panel's top-left corner on
// LAYOUT-MOCKUP.svg. The air-quality panel's own places are the layout's
// AirSpots, since its size differs between the layouts.
const (
	airLabelDrop            = 45
	triLeft, triTop         = 36, 26
	triWidth, triBottom     = 64, 86
	triEdge                 = 6
	bangY                   = 78
	warnTextX, warnTextY    = 120, 72
	columnRule              = 2
	footerTextY             = 66
	batteryW, batteryH      = 76, 44
	batteryTop, batteryEdge = 30, 5
	nubW, nubH              = 10, 20
	batteryInset            = 6
	batteryGap              = 16
	creditsUp               = 14
	// A panel's source sits on its top border: its baseline sourceDrop below
	// the border's top, so the capitals straddle the line, on a white strip
	// sourceMargin wider than the text each side.
	sourceDrop, sourceMargin   = 11, 10
	faultTitleY, faultTextY    = 600, 720
	faultMargin, faultMaxLines = 200, 8
	faultAdviceLines           = 2
)

var airLabels = [4]string{"PM2.5", "PM10", "NO2", "SO2"}

const (
	noAir        = "Air quality: no data yet"
	noNews       = "Headlines: no data yet"
	bang         = "!"
	faultAdvice  = "Tap the menu at the bottom right to turn the screen or close the dashboard."
	batteryBoltX = 0.5
)

func (c frame) air(v application.DashboardView) {
	r, at := c.p.g.Air, c.p.g.AirSpots
	c.Panel(r, layout.Radius, layout.Border, nil, edge(v.Air.Stale))
	c.sourceName(r, application.AirCredit)
	a := v.Air
	if !a.HasData {
		c.message(r, noAir)
		return
	}
	c.airFace(a.Band, float64(r.Min.X+at.Face.X), float64(r.Min.Y+at.Face.Y))
	c.Text(a.Band.String(), r.Min.X+at.Face.X, r.Min.Y+at.BandY, layout.AirBandPx, false, theme.Black, canvas.Middle)
	values := [4]string{a.PM25, a.PM10, a.NO2, a.SO2}
	for i, value := range values {
		x := r.Min.X + at.Cols[i%len(at.Cols)]
		y := r.Min.Y + at.Rows[i/len(at.Cols)]
		c.Text(value, x, y, layout.AirValuePx, false, theme.Black, canvas.Middle)
		c.Text(airLabels[i], x, y+airLabelDrop, layout.AirLabelPx, false, theme.Black, canvas.Middle)
	}
}

func (c frame) warning(w domain.Warning, stale bool) {
	r := c.p.g.Warning
	c.Panel(r, layout.Radius, layout.Border, theme.Warning(w.Level), edge(stale))
	c.sourceName(r, application.WarningCredit)
	x, y := float64(r.Min.X), float64(r.Min.Y)
	c.outline([][2]float64{
		{x + triLeft, y + triBottom}, {x + triLeft + triWidth/2, y + triTop}, {x + triLeft + triWidth, y + triBottom},
	}, triEdge, theme.Black)
	c.Text(bang, r.Min.X+triLeft+triWidth/2, r.Min.Y+bangY, layout.BadgePx, true, theme.Black, canvas.Middle)
	width := r.Max.X - layout.Pad - (r.Min.X + warnTextX)
	title := text.FitWords(w.Title, c.Fits(width, layout.WarningPx, false))
	c.Text(title, r.Min.X+warnTextX, r.Min.Y+warnTextY, layout.WarningPx, false, theme.Black, canvas.Start)
}

func (c frame) news(v application.DashboardView) {
	g := c.p.g
	r := g.NewsPanel(len(v.Warnings) > 0)
	c.Panel(r, layout.Radius, layout.Border, nil, edge(v.News.Stale))
	c.sourceName(r, v.News.Feed)
	hs := v.News.Headlines
	if !v.News.HasData || len(hs) == 0 {
		c.message(r, noNews)
		return
	}
	// The blocks may be fewer than the headlines: a portrait panel shows only
	// as many as fit whole (FR-045).
	blocks := g.HeadlineBlocks(r, len(hs))
	width := blocks[0].Dx()
	lines := min(layout.HeadlineDescLines, (blocks[0].Dy()-layout.HeadlinePx-layout.HeadlineDescGap)/layout.SummaryLineH)
	for i, b := range blocks {
		h, top, x := hs[i], b.Min.Y, b.Min.X
		title := text.FitWords(h.Title, c.Fits(width, layout.HeadlinePx, true))
		c.Text(title, x, top+layout.HeadlinePx, layout.HeadlinePx, true, theme.Black, canvas.Start)
		desc := text.WrapWords(h.Description, c.Fits(width, layout.SummaryPx, false), lines)
		for j, line := range desc {
			y := top + layout.HeadlinePx + layout.HeadlineDescGap + layout.SummaryPx + j*layout.SummaryLineH
			c.Text(line, x, y, layout.SummaryPx, false, theme.Black, canvas.Start)
		}
	}
	// A rule down the middle of each gap between columns.
	inner := r.Inset(layout.Pad)
	for _, b := range blocks {
		if b.Min.X > inner.Min.X && b.Min.Y == inner.Min.Y {
			x := b.Min.X - layout.HeadlineColumnGap/2
			c.Fill(image.Rect(x-columnRule/2, inner.Min.Y, x+columnRule/2, inner.Max.Y), theme.Black)
		}
	}
}

// sourceName writes where a panel's data comes from over its top border,
// cut to the panel's width (FR-046, FR-047).
func (c frame) sourceName(r image.Rectangle, name string) {
	x := r.Min.X + layout.Pad
	name = text.FitWords(name, c.Fits(r.Dx()-2*layout.Pad, layout.SourceNamePx, true))
	if name == "" {
		return
	}
	w := c.TextWidth(name, layout.SourceNamePx, true)
	c.Fill(image.Rect(x-sourceMargin, r.Min.Y-layout.Border, x+w+sourceMargin, r.Min.Y+2*layout.Border), theme.White)
	c.Text(name, x, r.Min.Y+sourceDrop, layout.SourceNamePx, true, theme.Black, canvas.Start)
}

func (c frame) footer(v application.DashboardView) {
	r := c.p.g.Footer
	c.Panel(r, layout.Radius, layout.Border, nil, theme.Black)
	updated := color.Color(theme.Black)
	if v.Stale {
		updated = theme.Stale
	}
	y := r.Min.Y + footerTextY
	c.Text(v.Updated, r.Min.X+layout.Pad, y, layout.UpdatedPx, false, updated, canvas.Start)
	c.Text(v.Battery.Text, c.batteryTextEnd(), y, layout.UpdatedPx, false, theme.Black, canvas.End)
	c.battery(v.Battery, c.batteryBox(v.Battery.Text))
	c.Text(v.Credits, r.Min.X+layout.Pad, r.Max.Y-creditsUp, layout.CreditsPx, false, theme.Black, canvas.Start)
	c.menuButton()
}

// batteryTextEnd is where the battery percentage ends, just left of the menu
// button.
func (c frame) batteryTextEnd() int { return c.p.g.MenuControl.Min.X - batteryGap }

// batteryBox is the battery body's rectangle for a given percentage text:
// the drawing sits left of the text, its nub between them.
func (c frame) batteryBox(text string) image.Rectangle {
	textStart := c.batteryTextEnd() - c.TextWidth(text, layout.UpdatedPx, false)
	top := c.p.g.Footer.Min.Y + batteryTop
	return image.Rect(textStart-batteryGap-nubW-batteryW, top, textStart-batteryGap-nubW, top+batteryH)
}

// batteryColour is the charge's colour: red when low, green when good,
// yellow between (FR-021).
func batteryColour(b application.BatteryView) color.RGBA {
	switch {
	case b.Low:
		return theme.BatteryLow
	case b.Good:
		return theme.BatteryOK
	}
	return theme.BatteryMid
}

func (c frame) battery(b application.BatteryView, body image.Rectangle) {
	c.Panel(body, batteryInset, batteryEdge, nil, theme.Black)
	mid := body.Min.Y + body.Dy()/2
	c.Fill(image.Rect(body.Max.X, mid-nubH/2, body.Max.X+nubW, mid+nubH/2), theme.Black)
	if !b.Known {
		return
	}
	inner := body.Inset(batteryInset)
	col := batteryColour(b)
	inner.Max.X = inner.Min.X + int(math.Round(float64(inner.Dx())*b.Fraction))
	c.Fill(inner, col)
	if b.Charging {
		cx, cy := float64(body.Min.X)+float64(body.Dx())*batteryBoltX, float64(mid)
		h := float64(body.Dy()) / 2
		c.Polygon([][2]float64{{cx + h/3, cy - h}, {cx - h/2, cy + h/6}, {cx, cy + h/6}, {cx - h/3, cy + h}, {cx + h/2, cy - h/6}, {cx, cy - h/6}}, theme.Black)
	}
}

// Dashboard draws the whole screen.
func (p *Painter) Dashboard(v application.DashboardView) *image.RGBA {
	c := p.newFrame()
	c.header(v)
	c.current(v)
	c.chart(v)
	c.forecast(v)
	c.air(v)
	if len(v.Warnings) > 0 {
		c.warning(v.Warnings[0], v.WarningsStale)
	}
	c.news(v)
	c.footer(v)
	return c.Img
}

// Fault draws a screen that states a problem in words, so a failure is never
// a blank or frozen panel. The menu button stays, so the screen can still be
// turned or closed.
func (p *Painter) Fault(title, detail string) *image.RGBA {
	c := p.newFrame()
	mid := p.g.Width / 2
	c.Text(title, mid, faultTitleY, layout.FaultTitlePx, true, theme.Black, canvas.Middle)
	width := p.g.Width - 2*faultMargin
	lineH := int(math.Ceil(layout.FaultTextPx * layout.LineSpacing))
	lines := text.WrapWords(detail, c.Fits(width, layout.FaultTextPx, false), faultMaxLines)
	lines = append(append(lines, ""), c.fitAdvice(width)...)
	for i, line := range lines {
		c.Text(line, mid, faultTextY+i*lineH, layout.FaultTextPx, false, theme.Black, canvas.Middle)
	}
	c.menuButton()
	return c.Img
}

// fitAdvice is the fault screen's advice, wrapped to width: one line in
// landscape, two in portrait's narrower frame.
func (c frame) fitAdvice(width int) []string {
	return text.WrapWords(faultAdvice, c.Fits(width, layout.FaultTextPx, false), faultAdviceLines)
}
