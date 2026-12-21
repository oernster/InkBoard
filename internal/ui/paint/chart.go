package paint

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	"inkboard/internal/application"
	"inkboard/internal/ui/layout"
	"inkboard/internal/ui/theme"

	"remarkablepro-common/ui/canvas"
)

// scaleStyle is the scales' and keys' style: bold, drawn solid, so every
// pixel of them is exactly the colour of the line or bars they name;
// thin text blended with white read lighter (FR-013 amendment 4).
const scaleStyle = canvas.SansBold

// chart draws the outlook panel: the temperature line over the chance of
// rain as bars, each with its scale and key (FR-013, FR-014).
func (c frame) chart(v application.DashboardView) {
	r := c.p.g.Chart
	c.Panel(r, layout.Radius, layout.Border, nil, edge(v.Weather.Stale))
	c.sourceName(r, application.WeatherCredit)
	w := v.Weather
	if !w.HasData {
		c.message(r, noWeather)
		return
	}
	if len(w.Hours) == 0 || len(w.Axis) == 0 {
		c.message(r, noOutlook)
		return
	}
	left, right := float64(r.Min.X+plotLeft), float64(r.Max.X-plotRight)
	top, bottom := float64(r.Min.Y+plotTop), float64(r.Max.Y-plotBottomUp)
	lo, hi := w.Axis[0].Value, w.Axis[len(w.Axis)-1].Value
	yFor := func(t float64) float64 { return bottom - (t-lo)/(hi-lo)*(bottom-top) }
	for i, tick := range w.Axis {
		y := yFor(tick.Value)
		c.SolidText(tick.Label, r.Min.X+axisLabelX, int(y)+axisLabelUp, layout.ScalePx, scaleStyle, theme.TemperatureLine, canvas.End)
		if label, ok := rainLabel(i, len(w.Axis)); ok {
			c.SolidText(label, int(right)+rainLabelGap, int(y)+axisLabelUp, layout.ScalePx, scaleStyle, theme.RainBar, canvas.Start)
		}
		for x := left; x < right; x += gridDash * dashCycle {
			c.Fill(image.Rect(int(x), int(y)-gridWidth/2, int(math.Min(x+gridDash, right)), int(y)+gridWidth/2), theme.Black)
		}
	}
	n := len(w.Hours)
	step := (right - left) / float64(n)
	pts := make([][2]float64, n)
	shown, _ := c.hourLabelsShown(w.Hours, left, step)
	for i, h := range w.Hours {
		x := left + step*(float64(i)+0.5)
		pts[i] = [2]float64{x, yFor(h.Temperature)}
		bar := float64(h.RainChancePercent) / percentScale * (bottom - top) * rainScale
		half := step * rainBarShare / 2
		c.Fill(image.Rect(int(x-half), int(bottom-bar), int(x+half), int(bottom)), theme.RainBar)
		if shown[i] {
			c.Text(h.Label, int(x), r.Max.Y-hourLabelUp, layout.HourPx, false, theme.Black, canvas.Middle)
		}
	}
	c.Polyline(pts, curveWidth, func(int) color.Color { return theme.TemperatureLine })
	c.Text(timeLegend, r.Min.X+timeLegendX, r.Max.Y-hourLabelUp, layout.HourPx, false, theme.Black, canvas.End)
	c.SolidText(w.TemperatureLegend, int(left), r.Max.Y-legendUp, layout.ScalePx, scaleStyle, theme.TemperatureLine, canvas.Start)
	c.SolidText(rainLegend, rainKeyEnd(r), r.Max.Y-legendUp, layout.ScalePx, scaleStyle, theme.RainBar, canvas.End)
}

// rainKeyEnd is where the bars' key ends in the chart panel r: under the
// rain scale, inside the border by the room the scale keeps from it.
func rainKeyEnd(r image.Rectangle) int { return r.Max.X - layout.Border - rainLabelGap }

// rainLabel is the rain scale's label for grid line i of lines, counted
// from the bottom: the chance of rain a bar reaching that line stands for
// (FR-013 amendment 3). The lines are evenly spaced and a certain chance
// fills rainScale of the plot, so false above the line a certain chance
// reaches.
func rainLabel(i, lines int) (string, bool) {
	percent := float64(i) / float64(lines-1) / rainScale * percentScale
	if percent > percentScale {
		return "", false
	}
	return fmt.Sprintf("%d%s", int(math.Round(percent)), unitPercent), true
}

// hoursPerDay is the hours in a day; a label spacing divides it, so the
// labels fall on the same clock hours every day.
const hoursPerDay = int(24 * time.Hour / time.Hour)

// labelSpacings is every whole number of hours dividing a day, smallest first.
func labelSpacings() []int {
	var out []int
	for every := 1; every <= hoursPerDay; every++ {
		if hoursPerDay%every == 0 {
			out = append(out, every)
		}
	}
	return out
}

// hourLabelsShown is which hours' labels are drawn, the hours spaced step
// apart from left: those on every n-th clock hour for the smallest n
// dividing a day at which each label starts over the plot and keeps
// hourLabelGap from the one before (FR-013 amendment 5). The labels are
// evenly spaced and as many as the plot's width allows; a day's spacing,
// one label, always fits.
func (c frame) hourLabelsShown(hours []application.HourView, left, step float64) ([]bool, int) {
	spacings := labelSpacings()
	for _, every := range spacings {
		if shown, ok := c.hoursApart(hours, left, step, every); ok {
			return shown, every
		}
	}
	every := spacings[len(spacings)-1]
	shown, _ := c.hoursApart(hours, left, step, every)
	return shown, every
}

// hoursApart is the labels on every n-th clock hour that start over the
// plot; also whether each keeps hourLabelGap from the one before.
func (c frame) hoursApart(hours []application.HourView, left, step float64, every int) ([]bool, bool) {
	shown := make([]bool, len(hours))
	lastEnd, fits := math.Inf(-1), true
	for i, h := range hours {
		x := left + step*(float64(i)+0.5)
		if h.Hour%every != 0 || !c.clearOfTime(h.Label, x, left) {
			continue
		}
		half := float64(c.TextWidth(h.Label, layout.HourPx, false)) / 2
		if x-half-lastEnd < hourLabelGap {
			fits = false
		}
		shown[i], lastEnd = true, x+half
	}
	return shown, fits
}

// clearOfTime is whether an hour's label centred on x starts at least
// hourLabelGap after "Time", which ends timeLegendX into the panel whose
// plot starts at left: so midnight's label, reaching a little into the
// margin, is drawn (FR-013 amendment 6) while a wider one is left off.
func (c frame) clearOfTime(label string, x, left float64) bool {
	timeEnd := left - plotLeft + timeLegendX
	return x-float64(c.TextWidth(label, layout.HourPx, false))/2 >= timeEnd+hourLabelGap
}
