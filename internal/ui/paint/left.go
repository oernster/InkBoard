package paint

import (
	"image"
	"image/color"

	"inkboard/internal/application"
	"inkboard/internal/ui/layout"
	"inkboard/internal/ui/theme"

	"remarkablepro-common/ui/canvas"
)

// Offsets inside the weather panels, measured from each panel's top-left
// corner on the landscape drawing. Where a panel's size differs between the
// layouts, the offset is measured from the edge it keeps to (the ...FromRight
// and ...Up names), so landscape keeps its mock-up positions exactly.
const (
	dateX, dateY       = 32, 100
	sunFromRight       = 300
	sunRadiusSmall     = 16
	sunHorizon         = 20
	sunTextGap         = 30
	sunriseY, sunsetY  = 48, 108
	sunTextDrop        = 16
	moonFromRight      = 66
	moonRadius         = 44
	moonEdge           = 4
	tempX, tempY       = 24, 276
	unitGap, unitY     = 8, 106
	iconY, conditionY  = 150, 322
	iconBeforeReadings = 220
	// iconReach is the farthest a full-size weather icon reaches left of
	// its centre: Mainly clear and Showers by day, measured 2026-12-21 and
	// held by TestWeatherIconsStayWithinTheirReach.
	iconReach = 134
	// iconClearance is the white kept between the temperature's unit and
	// the weather icon.
	iconClearance            = 16
	conditionBeforeReadings  = 235
	placeInset, placeY       = 24, 52
	readingsFromRight        = 320
	readingIcon              = 24
	readingValue             = 80
	readingUnitGap           = 12
	windY, windTextY         = 102, 124
	humidityY, humidityTextY = 201, 226
	pressureY                = 306
	badgeRadius              = 8
	// Both badges are one shape (FR-010 amendment 2): their word at the
	// list's size, on its baseline, inside bandPadX and bandPadY.
	bandPadX, bandPadY  = 12, 4
	plotLeft, plotRight = 116, 140
	// rainLabelGap is the room between the plot's right and the rain
	// scale's labels, as the temperature's keep on the left.
	rainLabelGap = plotLeft - axisLabelX
	// hourLabelGap is the least room between two hour labels; one that
	// would come closer to the label before it is left off.
	hourLabelGap            = rainLabelGap
	plotTop, plotBottomUp   = 62, 98
	axisLabelX, axisLabelUp = 96, 10
	// timeLegendX is where "Time" ends, short of the scale's labels, so
	// the first hour's label keeps hourLabelGap from it.
	timeLegendX           = 80
	gridDash, gridWidth   = 8, 2
	curveWidth            = 10
	rainScale             = 0.5
	rainBarShare          = 0.7
	hourLabelUp, legendUp = 50, 15
	// legendGap is the least room between the line's key (at the plot's left)
	// and the bars' key (at its right).
	legendGap = 40
	dayNameY  = 80
	// dayIconScale is the icon's size when the day name and temperatures
	// are dayIconSpan apart, as on the landscape drawing; a shorter panel
	// shrinks it in proportion so it clears both.
	dayIconScale, dayIconSpan = 0.6, 260
	// Each forecast temperature starts dayTempGap from its column's
	// middle and ends at least dayTempEdge short of its edge, so a day's
	// pair sits closer together than two days' temperatures do.
	dayTempUp, dayTempGap, dayTempEdge = 36, 4, 8
	// The day's icon sits this share of the way from the day name down to
	// the temperatures.
	dayIconNum, dayIconDen = 5, 13
)

const (
	rainLegend   = "bars: chance of rain (%)"
	timeLegend   = "Time"
	noWeather    = "Weather: no data yet"
	noOutlook    = "No hourly forecast"
	unitPercent  = "%"
	labelMax     = "Max "
	labelMin     = "Min "
	labelUV      = "UV"
	percentScale = 100.0
	dashCycle    = 2
)

func (c frame) header(v application.DashboardView) {
	r := c.p.g.Header
	c.Panel(r, layout.Radius, layout.Border, nil, theme.Black)
	// The date is the tablet's own; the sun and moon are Open-Meteo's.
	c.sourceName(r, application.WeatherCredit)
	room := r.Max.X - sunFromRight - sunRadiusSmall - sunTextGap - (r.Min.X + dateX)
	c.Text(v.Date, r.Min.X+dateX, r.Min.Y+dateY, c.fitSize(v.Date, room, layout.DatePx, false), false, theme.Black, canvas.Start)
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
		c.Disc(x, y, sunRadiusSmall, s.col)
		c.Line(x-sunRadiusSmall, y+sunHorizon, x+sunRadiusSmall, y+sunHorizon, layout.Border, theme.Black)
		c.Text(s.time, int(x)+sunTextGap, int(y)+sunTextDrop, layout.SunTimePx, false, theme.Black, canvas.Start)
	}
	c.moon(float64(r.Max.X-moonFromRight), float64(r.Min.Y+r.Dy()/2), moonRadius, w.MoonPhase, moonEdge)
}

// fitSize is the largest size up to want at which s fits room, never below
// the legibility floor (NFR-LEGIBLE-001).
func (c frame) fitSize(s string, room, want int, bold bool) int {
	return c.fitDown(s, room, want, layout.MinReadingPx, bold)
}

// fitDown is the largest size from want down to floor at which s fits
// room; floor when none does.
func (c frame) fitDown(s string, room, want, floor int, bold bool) int {
	size := want
	for size > floor && c.TextWidth(s, size, bold) > room {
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

func (c frame) message(r image.Rectangle, text string) {
	c.Text(text, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2, layout.ConditionPx, false, theme.Black, canvas.Middle)
}

func (c frame) forecast(v application.DashboardView) {
	r := c.p.g.Forecast
	c.Panel(r, layout.Radius, layout.Border, nil, edge(v.Weather.Stale))
	c.sourceName(r, application.WeatherCredit)
	days := v.Weather.Days
	if !v.Weather.HasData {
		c.message(r, noWeather)
		return
	}
	if len(days) == 0 {
		return
	}
	left, colW := forecastColumns(r)
	tempY := r.Max.Y - dayTempUp
	size, stacked := c.dayTemps(days, colW)
	maxY := tempY
	if stacked {
		maxY -= stackStep(size)
	}
	span := maxY - r.Min.Y - dayNameY
	iconY := r.Min.Y + dayNameY + span*dayIconNum/dayIconDen
	iconScale := dayIconScale * min(1, float64(span)/dayIconSpan)
	for i, d := range days {
		cx := left + colW*i + colW/2
		c.Text(d.Name, cx, r.Min.Y+dayNameY, layout.DayNamePx, false, theme.Black, canvas.Middle)
		c.weather(d.Condition, true, float64(cx), float64(iconY), iconScale)
		if stacked {
			c.Text(d.Max, cx, maxY, size, false, theme.Max, canvas.Middle)
			c.Text(d.Min, cx, tempY, size, false, theme.Min, canvas.Middle)
			continue
		}
		c.Text(d.Max, cx-dayTempGap, tempY, size, false, theme.Max, canvas.End)
		c.Text(d.Min, cx+dayTempGap, tempY, size, false, theme.Min, canvas.Start)
	}
}

// stackStep is how far a stacked maximum sits above its minimum.
func stackStep(size int) int { return int(float64(size) * layout.LineSpacing) }

// forecastColumns are the forecast's day columns across r, inside the
// panel by the place name's inset on each side so the outer days'
// temperatures keep clear of the border: the first column's left and
// each column's width.
func forecastColumns(r image.Rectangle) (left, width int) {
	return r.Min.X + placeInset, (r.Dx() - placeInset - placeInset) / application.ForecastDays
}

// dayTemps is how every forecast temperature is drawn, each with its unit
// (FR-015 amendment 1): side by side at the largest size up to DayTempPx at
// which the widest fits between its column's middle and edge, never below
// DayTempMinPx; stacked, the maximum over the minimum across the column,
// when even DayTempMinPx does not fit beside (FR-015 amendment 2).
func (c frame) dayTemps(days []application.DayView, colW int) (size int, stacked bool) {
	if size, ok := c.dayTempsIn(days, colW/2-dayTempGap-dayTempEdge); ok {
		return size, false
	}
	size, _ = c.dayTempsIn(days, colW-2*dayTempEdge)
	return size, true
}

// dayTempsIn is the largest size from DayTempPx down to DayTempMinPx at
// which every temperature fits room; also whether that size does.
func (c frame) dayTempsIn(days []application.DayView, room int) (int, bool) {
	size, fits := layout.DayTempPx, true
	for _, d := range days {
		for _, s := range []string{d.Max, d.Min} {
			size = c.fitDown(s, room, size, layout.DayTempMinPx, false)
			fits = fits && c.TextWidth(s, size, false) <= room
		}
	}
	return size, fits
}
