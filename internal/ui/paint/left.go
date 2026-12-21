package paint

import (
	"image"
	"image/color"
	"math"

	"inkboard/internal/application"
	"inkboard/internal/ui/layout"
	"inkboard/internal/ui/theme"

	"remarkablepro-common/ui/canvas"
)

// Offsets inside the weather panels, measured from each panel's top-left
// corner on LAYOUT-MOCKUP.svg. Where a panel's size differs between the
// layouts, the offset is measured from the edge it keeps to (the ...FromRight
// and ...Up names), so landscape keeps its mock-up positions exactly.
const (
	dateX, dateY      = 32, 100
	sunFromRight      = 300
	sunRadiusSmall    = 16
	sunHorizon        = 20
	sunTextGap        = 30
	sunriseY, sunsetY = 48, 108
	sunTextDrop       = 16
	moonFromRight     = 66
	moonRadius        = 44
	moonEdge          = 4
	tempX, tempY      = 24, 276
	unitGap, unitY    = 8, 106
	// The maximum and minimum sit a little lower than on the mock-up while
	// the condition sits higher: the UV row shares their line (FR-010).
	maxMinX, maxMinY   = 32, 396
	maxMinGap          = 32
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
	// The UV row follows the minimum after uvRowGap: the "UV" badge, the
	// index and the band's badge, each after uvGap. Both badges are one
	// shape (FR-010 amendment 2): their word at the row's size, on its
	// baseline, inside bandPadX and bandPadY.
	uvRowGap                = 40
	uvGap                   = 24
	bandPadX, bandPadY      = 12, 4
	plotLeft, plotRight     = 116, 30
	plotTop, plotBottomUp   = 62, 98
	axisLabelX, axisLabelUp = 96, 10
	gridDash, gridWidth     = 8, 2
	curveWidth              = 10
	rainScale               = 0.5
	rainBarShare            = 0.7
	hourLabelUp, legendUp   = 50, 15
	// legendGap is the least room between the line's key (at the plot's left)
	// and the bars' key (at its right).
	legendGap = 40
	dayNameY  = 80
	// dayIconScale is the icon's size when the day name and temperatures
	// are dayIconSpan apart, as on LAYOUT-MOCKUP.svg; a shorter panel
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
	rainLegend   = "bars: chance of rain"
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

// iconLeft is the farthest left the current conditions' weather icon can
// reach in r.
func iconLeft(r image.Rectangle) int {
	return r.Max.X - readingsFromRight - iconBeforeReadings - iconReach
}

// temperatureSize is the size the temperature is drawn at in r: the largest
// up to TemperaturePx at which it and its unit end clear of the weather
// icon (a "-20" in landscape would otherwise run into it).
func (c frame) temperatureSize(r image.Rectangle, temp, unit string) int {
	room := iconLeft(r) - iconClearance - (r.Min.X + tempX) - unitGap - c.TextWidth(unit, layout.UnitPx, false)
	return c.fitSize(temp, room, layout.TemperaturePx, true)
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

func (c frame) current(v application.DashboardView) {
	r := c.p.g.Current
	c.Panel(r, layout.Radius, layout.Border, nil, edge(v.Weather.Stale))
	c.sourceName(r, application.WeatherCredit)
	c.Text(v.PlaceName, r.Max.X-placeInset, r.Min.Y+placeY, layout.PlacePx, false, theme.Black, canvas.End)
	w := v.Weather
	if !w.HasData {
		c.message(r, noWeather)
		return
	}
	end := c.Text(w.Temperature, r.Min.X+tempX, r.Min.Y+tempY, c.temperatureSize(r, w.Temperature, w.TemperatureUnit), true, theme.Black, canvas.Start)
	c.Text(w.TemperatureUnit, end+unitGap, r.Min.Y+unitY, layout.UnitPx, false, theme.Black, canvas.Start)
	if w.Max != "" {
		end = c.Text(labelMax+w.Max, r.Min.X+maxMinX, r.Min.Y+maxMinY, layout.MaxMinPx, false, theme.Max, canvas.Start)
		c.Text(labelMin+w.Min, end+maxMinGap, r.Min.Y+maxMinY, layout.MaxMinPx, false, theme.Min, canvas.Start)
	}
	x := r.Max.X - readingsFromRight
	c.weather(w.Condition, w.IsDay, float64(x-iconBeforeReadings), float64(r.Min.Y+iconY), 1)
	c.Text(w.Condition.String(), x-conditionBeforeReadings, r.Min.Y+conditionY, layout.ConditionPx, false, theme.Black, canvas.Middle)

	c.windArrow(w.WindTowards, float64(x+readingIcon), float64(r.Min.Y+windY), theme.WindBand(w.WindBand))
	c.reading(w.Wind, w.WindUnit, x+readingValue, r.Min.Y+windTextY)
	c.droplet(float64(x+readingIcon), float64(r.Min.Y+humidityY))
	c.reading(w.Humidity, unitPercent, x+readingValue, r.Min.Y+humidityTextY)
	c.Text(w.Pressure, x, r.Min.Y+pressureY, layout.ConditionPx, false, theme.Black, canvas.Start)
	if w.UVIndex == "" {
		return
	}
	y := r.Min.Y + maxMinY
	badge, indexX, named := c.uvRow(c.uvStart(w.Max, w.Min, r), y, w.UVIndex, w.UVBand.String())
	bg := theme.UVBand(w.UVBand)
	c.pill(badge, labelUV, y, bg)
	c.Text(w.UVIndex, indexX, y, layout.MaxMinPx, false, theme.Black, canvas.Start)
	c.pill(named, w.UVBand.String(), y, bg)
}

// pill draws word in a badge filled with bg at r, on the baseline y, in the
// colour that reads on bg.
func (c frame) pill(r image.Rectangle, word string, y int, bg color.RGBA) {
	c.Polygon(canvas.RoundRectPoints(r, badgeRadius), bg)
	c.Text(word, r.Min.X+bandPadX, y, layout.MaxMinPx, false, theme.On(bg), canvas.Start)
}

// uvStart is where the UV row starts in r: after the minimum, else where
// the maximum would be when there is none.
func (c frame) uvStart(maxText, minText string, r image.Rectangle) int {
	x := r.Min.X + maxMinX
	if maxText == "" {
		return x
	}
	x += c.TextWidth(labelMax+maxText, layout.MaxMinPx, false) + maxMinGap
	return x + c.TextWidth(labelMin+minText, layout.MaxMinPx, false) + uvRowGap
}

// uvRow is where the UV row's parts sit when it starts at x on the line
// whose baseline is y: the "UV" badge, the index's start and the badge
// naming the band, all on one row so the name reads as the index's
// (FR-010).
func (c frame) uvRow(x, y int, index, band string) (badge image.Rectangle, indexX int, named image.Rectangle) {
	badge = c.pillAt(x, y, labelUV)
	indexX = badge.Max.X + uvGap
	named = c.pillAt(indexX+c.TextWidth(index, layout.MaxMinPx, false)+uvGap, y, band)
	return badge, indexX, named
}

// pillAt is the badge holding word from x, its text on the baseline y.
func (c frame) pillAt(x, y int, word string) image.Rectangle {
	ascent, descent := c.TextHeight(layout.MaxMinPx, false)
	return image.Rect(x, y-ascent-bandPadY, x+c.TextWidth(word, layout.MaxMinPx, false)+2*bandPadX, y+descent+bandPadY)
}

// reading draws a value with its unit beside it in smaller type.
func (c frame) reading(value, unit string, x, y int) {
	end := c.Text(value, x, y, layout.ReadingPx, false, theme.Black, canvas.Start)
	c.Text(unit, end+readingUnitGap, y, layout.ReadingUnitPx, false, theme.Black, canvas.Start)
}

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
	for _, tick := range w.Axis {
		y := yFor(tick.Value)
		c.Text(tick.Label, r.Min.X+axisLabelX, int(y)+axisLabelUp, layout.AxisPx, false, theme.Black, canvas.End)
		for x := left; x < right; x += gridDash * dashCycle {
			c.Fill(image.Rect(int(x), int(y)-gridWidth/2, int(math.Min(x+gridDash, right)), int(y)+gridWidth/2), theme.Black)
		}
	}
	n := len(w.Hours)
	step := (right - left) / float64(n)
	pts := make([][2]float64, n)
	for i, h := range w.Hours {
		x := left + step*(float64(i)+0.5)
		pts[i] = [2]float64{x, yFor(h.Temperature)}
		bar := float64(h.RainChancePercent) / percentScale * (bottom - top) * rainScale
		half := step * rainBarShare / 2
		c.Fill(image.Rect(int(x-half), int(bottom-bar), int(x+half), int(bottom)), theme.RainBar)
		if h.Label != "" && c.overPlot(h.Label, x, left) {
			c.Text(h.Label, int(x), r.Max.Y-hourLabelUp, layout.AxisPx, false, theme.Black, canvas.Middle)
		}
	}
	c.Polyline(pts, curveWidth, func(int) color.Color { return theme.TemperatureLine })
	c.Text(timeLegend, r.Min.X+axisLabelX, r.Max.Y-hourLabelUp, layout.AxisPx, false, theme.Black, canvas.End)
	c.Text(w.TemperatureLegend, int(left), r.Max.Y-legendUp, layout.AxisPx, false, theme.TemperatureLine, canvas.Start)
	c.Text(rainLegend, int(right), r.Max.Y-legendUp, layout.AxisPx, false, theme.Water, canvas.End)
}

// overPlot is whether an hour's label centred on x starts at or after the
// plot's left, so it stays clear of "Time" in the margin; the first hour's
// can reach into it and is then left off (FR-013 amendment 1).
func (c frame) overPlot(label string, x, left float64) bool {
	return x-float64(c.TextWidth(label, layout.AxisPx, false))/2 >= left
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
	span := tempY - r.Min.Y - dayNameY
	iconY := r.Min.Y + dayNameY + span*dayIconNum/dayIconDen
	iconScale := dayIconScale * min(1, float64(span)/dayIconSpan)
	size := c.dayTempSize(days, colW)
	for i, d := range days {
		cx := left + colW*i + colW/2
		c.Text(d.Name, cx, r.Min.Y+dayNameY, layout.DayNamePx, false, theme.Black, canvas.Middle)
		c.weather(d.Condition, true, float64(cx), float64(iconY), iconScale)
		c.Text(d.Max, cx-dayTempGap, tempY, size, false, theme.Max, canvas.End)
		c.Text(d.Min, cx+dayTempGap, tempY, size, false, theme.Min, canvas.Start)
	}
}

// forecastColumns are the forecast's day columns across r, inside the
// panel by the place name's inset on each side so the outer days'
// temperatures keep clear of the border: the first column's left and
// each column's width.
func forecastColumns(r image.Rectangle) (left, width int) {
	return r.Min.X + placeInset, (r.Dx() - placeInset - placeInset) / application.ForecastDays
}

// dayTempSize is the one size every forecast temperature is drawn at, each
// with its unit: the largest up to DayTempPx at which the widest fits
// between its column's middle and edge, never below DayTempMinPx (FR-015
// amendment 1).
func (c frame) dayTempSize(days []application.DayView, colW int) int {
	room := colW/2 - dayTempGap - dayTempEdge
	size := layout.DayTempPx
	for _, d := range days {
		for _, s := range []string{d.Max, d.Min} {
			size = c.fitDown(s, room, size, layout.DayTempMinPx, false)
		}
	}
	return size
}
