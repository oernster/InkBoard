package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/ui/layout"
	"remarkablepro-display/internal/ui/theme"
)

// Offsets inside the weather panels, measured from each panel's top-left
// corner on LAYOUT-MOCKUP.svg. Where a panel's size differs between the
// layouts, the offset is measured from the edge it keeps to (the ...FromRight
// and ...Up names), so landscape keeps its mock-up positions exactly.
const (
	dateX, dateY             = 32, 100
	sunFromRight             = 300
	sunRadiusSmall           = 16
	sunHorizon               = 20
	sunTextGap               = 30
	sunriseY, sunsetY        = 48, 108
	sunTextDrop              = 16
	moonFromRight            = 66
	moonRadius               = 44
	moonEdge                 = 4
	tempX, tempY             = 24, 276
	unitGap, unitY           = 8, 106
	maxMinX, maxMinY         = 32, 390
	maxMinGap                = 32
	iconY, conditionY        = 150, 346
	iconBeforeReadings       = 220
	conditionBeforeReadings  = 235
	placeInset, placeY       = 24, 52
	readingsFromRight        = 320
	readingIcon              = 24
	readingValue             = 80
	readingUnitGap           = 12
	windY, windTextY         = 102, 124
	humidityY, humidityTextY = 201, 226
	pressureY                = 306
	badgeY, badgeW, badgeH   = 336, 64, 52
	badgeRadius              = 8
	uvTextY                  = 382
	uvGap                    = 24
	plotLeft, plotRight      = 116, 30
	plotTop, plotBottomUp    = 62, 98
	axisLabelX, axisLabelUp  = 96, 10
	gridDash, gridWidth      = 8, 2
	curveWidth               = 10
	rainScale                = 0.5
	rainBarShare             = 0.7
	hourLabelUp, legendUp    = 50, 15
	dayNameY                 = 80
	// dayIconScale is the icon's size when the day name and temperatures
	// are dayIconSpan apart, as on LAYOUT-MOCKUP.svg; a shorter panel
	// shrinks it in proportion so it clears both.
	dayIconScale, dayIconSpan = 0.6, 260
	dayTempUp, dayTempGap     = 36, 8
	// The day's icon sits this share of the way from the day name down to
	// the temperatures.
	dayIconNum, dayIconDen = 5, 13
)

const (
	rainLegend   = "bars: chance of rain"
	noWeather    = "Weather: no data yet"
	noOutlook    = "No hourly forecast"
	unitCelsius  = "°C"
	unitKmh      = "km/h"
	unitPercent  = "%"
	labelMax     = "Max "
	labelMin     = "Min "
	labelUV      = "UV"
	percentScale = 100.0
	dashCycle    = 2
)

func (c canvas) header(v application.DashboardView) {
	r := c.p.g.Header
	c.panel(r, layout.Radius, layout.Border, nil, theme.Black)
	room := r.Max.X - sunFromRight - sunRadiusSmall - sunTextGap - (r.Min.X + dateX)
	c.text(v.Date, r.Min.X+dateX, r.Min.Y+dateY, c.fitSize(v.Date, room, layout.DatePx), false, theme.Black, Start)
	w := v.Weather
	if !w.HasData {
		return
	}
	x := float64(r.Max.X - sunFromRight)
	for _, s := range []struct {
		y    int
		col  color.Color
		time string
	}{{sunriseY, theme.Sun, w.Sunrise}, {sunsetY, theme.Sunset, w.Sunset}} {
		y := float64(r.Min.Y + s.y)
		c.disc(x, y, sunRadiusSmall, s.col)
		c.line(x-sunRadiusSmall, y+sunHorizon, x+sunRadiusSmall, y+sunHorizon, layout.Border, theme.Black)
		c.text(s.time, int(x)+sunTextGap, int(y)+sunTextDrop, layout.SunTimePx, false, theme.Black, Start)
	}
	c.moon(float64(r.Max.X-moonFromRight), float64(r.Min.Y+r.Dy()/2), moonRadius, w.MoonPhase, moonEdge)
}

// fitSize is the largest size up to want at which s fits room, never below
// the legibility floor (NFR-LEGIBLE-001).
func (c canvas) fitSize(s string, room, want int) int {
	size := want
	for size > layout.MinReadingPx && c.textWidth(s, size, false) > room {
		size--
	}
	return size
}

// edge is a panel's outline colour: red once its data is stale (FR-023).
func edge(stale bool) color.Color {
	if stale {
		return theme.Stale
	}
	return theme.Black
}

func (c canvas) message(r image.Rectangle, text string) {
	c.text(text, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2, layout.ConditionPx, false, theme.Black, Middle)
}

func (c canvas) current(v application.DashboardView) {
	r := c.p.g.Current
	c.panel(r, layout.Radius, layout.Border, nil, edge(v.Weather.Stale))
	c.text(v.PlaceName, r.Max.X-placeInset, r.Min.Y+placeY, layout.PlacePx, false, theme.Black, End)
	w := v.Weather
	if !w.HasData {
		c.message(r, noWeather)
		return
	}
	end := c.text(w.Temperature, r.Min.X+tempX, r.Min.Y+tempY, layout.TemperaturePx, true, theme.Black, Start)
	c.text(unitCelsius, end+unitGap, r.Min.Y+unitY, layout.UnitPx, false, theme.Black, Start)
	if w.Max != "" {
		end = c.text(labelMax+w.Max, r.Min.X+maxMinX, r.Min.Y+maxMinY, layout.MaxMinPx, false, theme.Max, Start)
		c.text(labelMin+w.Min, end+maxMinGap, r.Min.Y+maxMinY, layout.MaxMinPx, false, theme.Min, Start)
	}
	x := r.Max.X - readingsFromRight
	c.weather(w.Condition, w.IsDay, float64(x-iconBeforeReadings), float64(r.Min.Y+iconY), 1)
	c.text(w.Condition.String(), x-conditionBeforeReadings, r.Min.Y+conditionY, layout.ConditionPx, false, theme.Black, Middle)

	c.windArrow(w.WindTowards, float64(x+readingIcon), float64(r.Min.Y+windY), theme.WindBand(w.WindBand))
	c.reading(w.WindKmh, unitKmh, x+readingValue, r.Min.Y+windTextY)
	c.droplet(float64(x+readingIcon), float64(r.Min.Y+humidityY))
	c.reading(w.Humidity, unitPercent, x+readingValue, r.Min.Y+humidityTextY)
	c.text(w.Pressure, x, r.Min.Y+pressureY, layout.ConditionPx, false, theme.Black, Start)
	if w.UVIndex == "" {
		return
	}
	badge := image.Rect(x, r.Min.Y+badgeY, x+badgeW, r.Min.Y+badgeY+badgeH)
	c.polygon(roundRectPoints(badge, badgeRadius), theme.UVBand(w.UVBand))
	c.text(labelUV, badge.Min.X+badgeW/2, badge.Max.Y-(badgeH-layout.BadgePx)/2, layout.BadgePx, true, theme.Black, Middle)
	end = c.text(w.UVIndex, x+readingValue, r.Min.Y+uvTextY, layout.MaxMinPx, false, theme.Black, Start)
	c.text(w.UVBand.String(), end+uvGap, r.Min.Y+uvTextY, layout.MaxMinPx, false, theme.Black, Start)
}

// reading draws a value with its unit beside it in smaller type.
func (c canvas) reading(value, unit string, x, y int) {
	end := c.text(value, x, y, layout.ReadingPx, false, theme.Black, Start)
	c.text(unit, end+readingUnitGap, y, layout.ReadingUnitPx, false, theme.Black, Start)
}

func (c canvas) chart(v application.DashboardView) {
	r := c.p.g.Chart
	c.panel(r, layout.Radius, layout.Border, nil, edge(v.Weather.Stale))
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
	for _, tick := range w.Axis {
		y := yFor(tick.Value)
		c.text(tick.Label, r.Min.X+axisLabelX, int(y)+axisLabelUp, layout.AxisPx, false, theme.Black, End)
		for x := left; x < right; x += gridDash * dashCycle {
			c.fill(image.Rect(int(x), int(y)-gridWidth/2, int(math.Min(x+gridDash, right)), int(y)+gridWidth/2), theme.Black)
		}
	}
	n := len(w.Hours)
	step := (right - left) / float64(n)
	pts := make([][2]float64, n)
	for i, h := range w.Hours {
		x := left + step*(float64(i)+0.5)
		pts[i] = [2]float64{x, yFor(h.TemperatureC)}
		bar := float64(h.RainChancePercent) / percentScale * (bottom - top) * rainScale
		half := step * rainBarShare / 2
		c.fill(image.Rect(int(x-half), int(bottom-bar), int(x+half), int(bottom)), theme.RainBar)
		if h.Label != "" {
			c.text(h.Label, int(x), r.Max.Y-hourLabelUp, layout.AxisPx, false, theme.Black, Middle)
		}
	}
	c.polyline(pts, curveWidth, func(i int) color.Color {
		return theme.Temperature((w.Hours[i-1].TemperatureC + w.Hours[i].TemperatureC) / 2)
	})
	c.text(rainLegend, int(right), r.Max.Y-legendUp, layout.AxisPx, false, theme.Water, End)
}

func (c canvas) forecast(v application.DashboardView) {
	r := c.p.g.Forecast
	c.panel(r, layout.Radius, layout.Border, nil, edge(v.Weather.Stale))
	days := v.Weather.Days
	if !v.Weather.HasData {
		c.message(r, noWeather)
		return
	}
	if len(days) == 0 {
		return
	}
	colW := r.Dx() / application.ForecastDays
	tempY := r.Max.Y - dayTempUp
	span := tempY - r.Min.Y - dayNameY
	iconY := r.Min.Y + dayNameY + span*dayIconNum/dayIconDen
	iconScale := dayIconScale * min(1, float64(span)/dayIconSpan)
	for i, d := range days {
		cx := r.Min.X + colW*i + colW/2
		c.text(d.Name, cx, r.Min.Y+dayNameY, layout.DayNamePx, false, theme.Black, Middle)
		c.weather(d.Condition, true, float64(cx), float64(iconY), iconScale)
		c.text(d.Max, cx-dayTempGap, tempY, layout.DayTempPx, false, theme.Max, End)
		c.text(d.Min, cx+dayTempGap, tempY, layout.DayTempPx, false, theme.Min, Start)
	}
}
