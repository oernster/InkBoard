package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
	"remarkablepro-display/internal/ui/theme"
)

// Offsets inside the other panels, from each panel's top-left corner on
// LAYOUT-MOCKUP.svg. The air-quality panel's own places are the layout's
// AirSpots, since its size differs between the layouts.
const (
	airLabelDrop               = 45
	triLeft, triTop            = 36, 26
	triWidth, triBottom        = 64, 86
	triEdge                    = 6
	bangY                      = 78
	warnTextX, warnTextY       = 120, 72
	columnRule                 = 2
	footerTextY                = 66
	batteryW, batteryH         = 76, 44
	batteryTop, batteryEdge    = 30, 5
	nubW, nubH                 = 10, 20
	batteryInset               = 6
	batteryGap                 = 16
	creditsUp                  = 14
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

func (c canvas) air(v application.DashboardView) {
	r, at := c.p.g.Air, c.p.g.AirSpots
	c.panel(r, layout.Radius, layout.Border, nil, edge(v.Air.Stale))
	a := v.Air
	if !a.HasData {
		c.message(r, noAir)
		return
	}
	c.airFace(a.Band, float64(r.Min.X+at.Face.X), float64(r.Min.Y+at.Face.Y))
	c.text(a.Band.String(), r.Min.X+at.Face.X, r.Min.Y+at.BandY, layout.AirBandPx, false, theme.Black, Middle)
	values := [4]string{a.PM25, a.PM10, a.NO2, a.SO2}
	for i, value := range values {
		x := r.Min.X + at.Cols[i%len(at.Cols)]
		y := r.Min.Y + at.Rows[i/len(at.Cols)]
		c.text(value, x, y, layout.AirValuePx, false, theme.Black, Middle)
		c.text(airLabels[i], x, y+airLabelDrop, layout.AirLabelPx, false, theme.Black, Middle)
	}
}

func (c canvas) warning(w domain.Warning, stale bool) {
	r := c.p.g.Warning
	c.panel(r, layout.Radius, layout.Border, theme.Warning(w.Level), edge(stale))
	x, y := float64(r.Min.X), float64(r.Min.Y)
	c.outline([][2]float64{
		{x + triLeft, y + triBottom}, {x + triLeft + triWidth/2, y + triTop}, {x + triLeft + triWidth, y + triBottom},
	}, triEdge, theme.Black)
	c.text(bang, r.Min.X+triLeft+triWidth/2, r.Min.Y+bangY, layout.BadgePx, true, theme.Black, Middle)
	width := r.Max.X - layout.Pad - (r.Min.X + warnTextX)
	title := domain.FitWords(w.Title, c.fits(width, layout.WarningPx, false))
	c.text(title, r.Min.X+warnTextX, r.Min.Y+warnTextY, layout.WarningPx, false, theme.Black, Start)
}

func (c canvas) news(v application.DashboardView) {
	g := c.p.g
	r := g.NewsPanel(len(v.Warnings) > 0)
	c.panel(r, layout.Radius, layout.Border, nil, edge(v.News.Stale))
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
		title := domain.FitWords(h.Title, c.fits(width, layout.HeadlinePx, true))
		c.text(title, x, top+layout.HeadlinePx, layout.HeadlinePx, true, theme.Black, Start)
		desc := domain.WrapWords(h.Description, c.fits(width, layout.SummaryPx, false), lines)
		for j, line := range desc {
			y := top + layout.HeadlinePx + layout.HeadlineDescGap + layout.SummaryPx + j*layout.SummaryLineH
			c.text(line, x, y, layout.SummaryPx, false, theme.Black, Start)
		}
	}
	// A rule down the middle of each gap between columns.
	inner := r.Inset(layout.Pad)
	for _, b := range blocks {
		if b.Min.X > inner.Min.X && b.Min.Y == inner.Min.Y {
			x := b.Min.X - layout.HeadlineColumnGap/2
			c.fill(image.Rect(x-columnRule/2, inner.Min.Y, x+columnRule/2, inner.Max.Y), theme.Black)
		}
	}
}

func (c canvas) footer(v application.DashboardView) {
	r := c.p.g.Footer
	c.panel(r, layout.Radius, layout.Border, nil, theme.Black)
	updated := color.Color(theme.Black)
	if v.Stale {
		updated = theme.Stale
	}
	y := r.Min.Y + footerTextY
	c.text(v.Updated, r.Min.X+layout.Pad, y, layout.UpdatedPx, false, updated, Start)
	c.text(v.Battery.Text, c.batteryTextEnd(), y, layout.UpdatedPx, false, theme.Black, End)
	c.battery(v.Battery, c.batteryBox(v.Battery.Text))
	c.text(v.Credits, r.Min.X+layout.Pad, r.Max.Y-creditsUp, layout.CreditsPx, false, theme.Black, Start)
	c.menuButton()
}

// batteryTextEnd is where the battery percentage ends, just left of the menu
// button.
func (c canvas) batteryTextEnd() int { return c.p.g.MenuControl.Min.X - batteryGap }

// batteryBox is the battery body's rectangle for a given percentage text:
// the drawing sits left of the text, its nub between them.
func (c canvas) batteryBox(text string) image.Rectangle {
	textStart := c.batteryTextEnd() - c.textWidth(text, layout.UpdatedPx, false)
	top := c.p.g.Footer.Min.Y + batteryTop
	return image.Rect(textStart-batteryGap-nubW-batteryW, top, textStart-batteryGap-nubW, top+batteryH)
}

func (c canvas) battery(b application.BatteryView, body image.Rectangle) {
	c.panel(body, batteryInset, batteryEdge, nil, theme.Black)
	mid := body.Min.Y + body.Dy()/2
	c.fill(image.Rect(body.Max.X, mid-nubH/2, body.Max.X+nubW, mid+nubH/2), theme.Black)
	if !b.Known {
		return
	}
	inner := body.Inset(batteryInset)
	col := theme.BatteryOK
	if b.Low {
		col = theme.BatteryLow
	}
	inner.Max.X = inner.Min.X + int(math.Round(float64(inner.Dx())*b.Fraction))
	c.fill(inner, col)
	if b.Charging {
		cx, cy := float64(body.Min.X)+float64(body.Dx())*batteryBoltX, float64(mid)
		h := float64(body.Dy()) / 2
		c.polygon([][2]float64{{cx + h/3, cy - h}, {cx - h/2, cy + h/6}, {cx, cy + h/6}, {cx - h/3, cy + h}, {cx + h/2, cy - h/6}, {cx, cy - h/6}}, theme.Black)
	}
}

// newFrame starts a white frame the size of the painter's layout.
func (p *Painter) newFrame() canvas {
	c := canvas{img: image.NewRGBA(image.Rect(0, 0, p.g.Width, p.g.Height)), p: p}
	c.fill(c.img.Bounds(), theme.White)
	return c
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
	return c.img
}

// Fault draws a screen that states a problem in words, so a failure is never
// a blank or frozen panel. The menu button stays, so the screen can still be
// turned or closed.
func (p *Painter) Fault(title, detail string) *image.RGBA {
	c := p.newFrame()
	mid := p.g.Width / 2
	c.text(title, mid, faultTitleY, layout.FaultTitlePx, true, theme.Black, Middle)
	width := p.g.Width - 2*faultMargin
	lineH := int(math.Ceil(layout.FaultTextPx * layout.LineSpacing))
	lines := domain.WrapWords(detail, c.fits(width, layout.FaultTextPx, false), faultMaxLines)
	lines = append(append(lines, ""), c.fitAdvice(width)...)
	for i, line := range lines {
		c.text(line, mid, faultTextY+i*lineH, layout.FaultTextPx, false, theme.Black, Middle)
	}
	c.menuButton()
	return c.img
}

// fitAdvice is the fault screen's advice, wrapped to width: one line in
// landscape, two in portrait's narrower frame.
func (c canvas) fitAdvice(width int) []string {
	return domain.WrapWords(faultAdvice, c.fits(width, layout.FaultTextPx, false), faultAdviceLines)
}
