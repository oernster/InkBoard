package paint

import (
	"image"
	"image/color"

	"inkboard/internal/application"
	"inkboard/internal/ui/layout"
	"inkboard/internal/ui/theme"

	"remarkablepro-common/ui/canvas"
)

// The list beside the temperature (FR-010 amendment 3): the maximum, the
// minimum, the "UV" badge with the index after uvGap, then the band's badge,
// one to a row from the baseline listTopY, listStep apart, starting listGap
// after the temperature's unit.
const (
	listTopY, listStep = 100, 76
	listGap            = 32
	uvGap              = 24
)

// listRow is one row of the list: plain text in col; with pill set, a
// badge holding text then, for the UV row, the index after it.
type listRow struct {
	text  string
	col   color.Color
	pill  bool
	index string
}

// listRows are the rows of the list for w: none for a value the view leaves
// empty.
func listRows(w application.WeatherView) []listRow {
	var rows []listRow
	if w.Max != "" {
		rows = append(rows, listRow{text: labelMax + w.Max, col: theme.Max}, listRow{text: labelMin + w.Min, col: theme.Min})
	}
	if w.UVIndex != "" {
		rows = append(rows, listRow{text: labelUV, pill: true, index: w.UVIndex}, listRow{text: w.UVBand.String(), pill: true})
	}
	return rows
}

// rowWidth is how wide a row of the list is drawn.
func (c frame) rowWidth(row listRow) int {
	if !row.pill {
		return c.TextWidth(row.text, layout.MaxMinPx, false)
	}
	w := c.pillAt(0, 0, row.text).Dx()
	if row.index != "" {
		w += uvGap + c.TextWidth(row.index, layout.MaxMinPx, false)
	}
	return w
}

// listWidth is the widest of the rows; zero for none.
func (c frame) listWidth(rows []listRow) int {
	widest := 0
	for _, row := range rows {
		widest = max(widest, c.rowWidth(row))
	}
	return widest
}

// iconLeft is the farthest left the current conditions' weather icon can
// reach in r.
func iconLeft(r image.Rectangle) int {
	return r.Max.X - readingsFromRight - iconBeforeReadings - iconReach
}

// conditionX is the middle of the condition's name under the icon in r.
func conditionX(r image.Rectangle) int {
	return r.Max.X - readingsFromRight - conditionBeforeReadings
}

// beforeIcon is where the temperature and its list must end in r, by
// iconClearance: short of the weather icon and of the condition's name
// under it, which can reach farther left than the icon.
func (c frame) beforeIcon(r image.Rectangle, condition string) int {
	named := conditionX(r) - c.TextWidth(condition, layout.ConditionPx, false)/2
	return min(iconLeft(r), named) - iconClearance
}

// temperatureSize is the size the temperature is drawn at in r: the largest
// from TemperaturePx down to MinReadingPx at which it, its unit at
// unitSize and a list listW wide after it end by limit, so a wide
// temperature shrinks to make room for the list.
func (c frame) temperatureSize(r image.Rectangle, temp, unit string, listW, limit int) int {
	room := limit - (r.Min.X + tempX)
	if listW > 0 {
		room -= listGap + listW
	}
	size := layout.TemperaturePx
	for size > layout.MinReadingPx && c.TextWidth(temp, size, true)+unitGap+c.TextWidth(unit, unitSize(size), false) > room {
		size--
	}
	return size
}

// unitSize is the temperature's unit at a temperature size: UnitPx at
// TemperaturePx, shrinking with the temperature down to the readings' own
// unit size, so a small temperature does not wear a large unit.
func unitSize(size int) int {
	return max(layout.ReadingUnitPx, layout.UnitPx*size/layout.TemperaturePx)
}

// unitBaseline is the unit's baseline in r at a temperature size: unitY at
// TemperaturePx, lowered in step with the temperature's height so the unit
// stays at its top.
func unitBaseline(r image.Rectangle, size int) int {
	return r.Min.Y + tempY - (tempY-unitY)*size/layout.TemperaturePx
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
	rows := listRows(w)
	limit := c.beforeIcon(r, w.Condition.String())
	size := c.temperatureSize(r, w.Temperature, w.TemperatureUnit, c.listWidth(rows), limit)
	end := c.Text(w.Temperature, r.Min.X+tempX, r.Min.Y+tempY, size, true, theme.Black, canvas.Start)
	end = c.Text(w.TemperatureUnit, end+unitGap, unitBaseline(r, size), unitSize(size), false, theme.Black, canvas.Start)
	c.list(rows, end+listGap, r.Min.Y+listTopY, theme.UVBand(w.UVBand))

	x := r.Max.X - readingsFromRight
	c.weather(w.Condition, w.IsDay, float64(x-iconBeforeReadings), float64(r.Min.Y+iconY), 1)
	c.Text(w.Condition.String(), conditionX(r), r.Min.Y+conditionY, layout.ConditionPx, false, theme.Black, canvas.Middle)
	c.windArrow(w.WindTowards, float64(x+readingIcon), float64(r.Min.Y+windY), theme.WindBand(w.WindBand))
	c.reading(w.Wind, w.WindUnit, x+readingValue, r.Min.Y+windTextY)
	c.droplet(float64(x+readingIcon), float64(r.Min.Y+humidityY))
	c.reading(w.Humidity, unitPercent, x+readingValue, r.Min.Y+humidityTextY)
	c.Text(w.Pressure, x, r.Min.Y+pressureY, layout.ConditionPx, false, theme.Black, canvas.Start)
}

// list draws rows from x, the first on the baseline top, each listStep
// below the last; badges are filled with bg.
func (c frame) list(rows []listRow, x, top int, bg color.RGBA) {
	for i, row := range rows {
		y := top + i*listStep
		if !row.pill {
			c.Text(row.text, x, y, layout.MaxMinPx, false, row.col, canvas.Start)
			continue
		}
		badge := c.pillAt(x, y, row.text)
		c.pill(badge, row.text, y, bg)
		if row.index != "" {
			c.Text(row.index, badge.Max.X+uvGap, y, layout.MaxMinPx, false, theme.Black, canvas.Start)
		}
	}
}

// pill draws word in a badge filled with bg at r, on the baseline y, in the
// colour that reads on bg.
func (c frame) pill(r image.Rectangle, word string, y int, bg color.RGBA) {
	c.Polygon(canvas.RoundRectPoints(r, badgeRadius), bg)
	c.Text(word, r.Min.X+bandPadX, y, layout.MaxMinPx, false, theme.On(bg), canvas.Start)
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
