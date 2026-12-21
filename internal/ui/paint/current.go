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
// minimum, then "UV" with one badge after it by uvGap, in the band's
// colour, holding the index and the band's name ("0: Low"), so a single
// coloured item carries the reading (FR-010 amendment 4); one to a row from the baseline listTopY, listStep apart, starting listGap
// after the temperature's unit.
const (
	listTopY, listStep = 100, 76
	listGap            = 32
	uvGap              = 24
)

// listRow is one row of the list: text in col, then, for the UV row, the
// badge after it by uvGap.
type listRow struct {
	text  string
	col   color.Color
	badge string
}

// uvBadge is what the UV badge holds: the index, then the band's name,
// "0: Low".
func uvBadge(index, band string) string { return index + uvJoin + band }

// uvJoin parts the index from the band's name in the UV badge.
const uvJoin = ": "

// listRows are the rows of the list for w: none for a value the view leaves
// empty.
func listRows(w application.WeatherView) []listRow {
	var rows []listRow
	if w.Max != "" {
		rows = append(rows, listRow{text: labelMax + w.Max, col: theme.Max}, listRow{text: labelMin + w.Min, col: theme.Min})
	}
	if w.UVIndex != "" {
		rows = append(rows, listRow{text: labelUV, col: theme.Black, badge: uvBadge(w.UVIndex, w.UVBand.String())})
	}
	return rows
}

// rowWidth is how wide a row of the list is drawn at px.
func (c frame) rowWidth(row listRow, px int) int {
	w := c.TextWidth(row.text, px, false)
	if row.badge != "" {
		w += uvGap + c.pillAt(0, 0, row.badge, px).Dx()
	}
	return w
}

// listWidth is the widest of the rows at px; zero for none.
func (c frame) listWidth(rows []listRow, px int) int {
	widest := 0
	for _, row := range rows {
		widest = max(widest, c.rowWidth(row, px))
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

// beforeIcon is where the temperature and its list must end in r: short of
// the weather icon by iconClearance. The condition's name under the icon
// can reach farther left but sits below the list's rows.
func beforeIcon(r image.Rectangle) int {
	return iconLeft(r) - iconClearance
}

// temperatureSize is the size the temperature is drawn at in r: the largest
// from TemperaturePx down to MinReadingPx at which it, its unit at
// unitSize and a list listW wide after it end by limit, so a wide
// temperature shrinks to make room for the list; also whether that size
// does end by limit.
func (c frame) temperatureSize(r image.Rectangle, temp, unit string, listW, limit int) (int, bool) {
	room := limit - (r.Min.X + tempX)
	if listW > 0 {
		room -= listGap + listW
	}
	width := func(size int) int {
		return c.TextWidth(temp, size, true) + unitGap + c.TextWidth(unit, unitSize(size), false)
	}
	size := layout.TemperaturePx
	for size > layout.MinReadingPx && width(size) > room {
		size--
	}
	return size, width(size) <= room
}

// currentSizes are the temperature's size and the list's in r: the
// temperature shrinks first, down to MinReadingPx, then the list, from
// MaxMinPx down to ReadingUnitPx, until the two end by limit (FR-010
// amendment 4).
func (c frame) currentSizes(r image.Rectangle, temp, unit string, rows []listRow, limit int) (tempPx, listPx int) {
	for listPx = layout.MaxMinPx; ; listPx-- {
		size, fits := c.temperatureSize(r, temp, unit, c.listWidth(rows, listPx), limit)
		if fits || listPx == layout.ReadingUnitPx {
			return size, listPx
		}
	}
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
	size, listPx := c.currentSizes(r, w.Temperature, w.TemperatureUnit, rows, beforeIcon(r))
	end := c.Text(w.Temperature, r.Min.X+tempX, r.Min.Y+tempY, size, true, theme.Black, canvas.Start)
	end = c.Text(w.TemperatureUnit, end+unitGap, unitBaseline(r, size), unitSize(size), false, theme.Black, canvas.Start)
	c.list(rows, end+listGap, r.Min.Y+listTopY, listPx, theme.UVBand(w.UVBand))

	x := r.Max.X - readingsFromRight
	c.weather(w.Condition, w.IsDay, float64(x-iconBeforeReadings), float64(r.Min.Y+iconY), 1)
	c.Text(w.Condition.String(), conditionX(r), r.Min.Y+conditionY, layout.ConditionPx, false, theme.Black, canvas.Middle)
	c.windArrow(w.WindTowards, float64(x+readingIcon), float64(r.Min.Y+windY), theme.WindBand(w.WindBand))
	c.reading(w.Wind, w.WindUnit, x+readingValue, r.Min.Y+windTextY)
	c.droplet(float64(x+readingIcon), float64(r.Min.Y+humidityY))
	c.reading(w.Humidity, unitPercent, x+readingValue, r.Min.Y+humidityTextY)
	c.Text(w.Pressure, x, r.Min.Y+pressureY, layout.ConditionPx, false, theme.Black, canvas.Start)
}

// list draws rows at px from x, the first on the baseline top, each
// listStep below the last; badges are filled with bg.
func (c frame) list(rows []listRow, x, top, px int, bg color.RGBA) {
	for i, row := range rows {
		y := top + i*listStep
		end := c.Text(row.text, x, y, px, false, row.col, canvas.Start)
		if row.badge != "" {
			c.pill(c.pillAt(end+uvGap, y, row.badge, px), row.badge, y, px, bg)
		}
	}
}

// pill draws word at px in a badge filled with bg at r, on the baseline y,
// in the colour that reads on bg.
func (c frame) pill(r image.Rectangle, word string, y, px int, bg color.RGBA) {
	c.Polygon(canvas.RoundRectPoints(r, badgeRadius), bg)
	c.Text(word, r.Min.X+bandPadX, y, px, false, theme.On(bg), canvas.Start)
}

// pillAt is the badge holding word at px from x, its text on the baseline
// y.
func (c frame) pillAt(x, y int, word string, px int) image.Rectangle {
	ascent, descent := c.TextHeight(px, false)
	return image.Rect(x, y-ascent-bandPadY, x+c.TextWidth(word, px, false)+2*bandPadX, y+descent+bandPadY)
}

// reading draws a value with its unit beside it in smaller type.
func (c frame) reading(value, unit string, x, y int) {
	end := c.Text(value, x, y, layout.ReadingPx, false, theme.Black, canvas.Start)
	c.Text(unit, end+readingUnitGap, y, layout.ReadingUnitPx, false, theme.Black, canvas.Start)
}
