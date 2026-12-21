package paint

import (
	"image"
	"image/color"
	"inkboard/internal/application"
	"testing"

	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"
	"inkboard/internal/ui/theme"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
)

// widestCondition is the longest condition name at its size.
func widestCondition(c frame) string {
	widest := ""
	// ConditionThunder is the last condition the domain declares.
	for cond := domain.ConditionUnknown; cond <= domain.ConditionThunder; cond++ {
		if c.TextWidth(cond.String(), layout.ConditionPx, false) > c.TextWidth(widest, layout.ConditionPx, false) {
			widest = cond.String()
		}
	}
	return widest
}

// listCases are the lists the panel must hold: the widest maximum and
// minimum with each UV band at a two-figure index, then no list at all.
func listCases() [][]listRow {
	var out [][]listRow
	for b := domain.UVLow; b <= domain.UVExtreme; b++ {
		out = append(out, listRows(application.WeatherView{Max: "104°", Min: "-30°", UVIndex: "11", UVBand: b}))
	}
	return append(out, nil)
}

// temps are the temperatures the panel must hold, cold and hot.
var temps = []string{"-5", "-20", "-50", "104", "7", "35"}

// TestTheTemperatureAndItsListClearTheWeatherIcon holds the temperature,
// its unit and the list after it short of the weather icon, in both layouts
// and units, with cold and hot temperatures and every list. The temperature
// shrinks first and only as far as it must, then the list, never below
// ReadingUnitPx (FR-010 amendments 3 and 4).
func TestTheTemperatureAndItsListClearTheWeatherIcon(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		r := g.Current
		limit := beforeIcon(r)
		if limit+iconClearance > iconLeft(r) {
			t.Errorf("%v: the list may reach %d, into the icon at %d", g.Layout, limit, iconLeft(r))
		}
		for _, u := range domain.AllUnits() {
			mark := application.TemperatureUnit(u)
			for _, rows := range listCases() {
				for _, temp := range temps {
					size, listPx := c.currentSizes(r, temp, mark, rows, limit)
					ends := func(px, lpx int) int {
						end := r.Min.X + tempX + c.TextWidth(temp, px, true) + unitGap + c.TextWidth(mark, unitSize(px), false)
						if listW := c.listWidth(rows, lpx); listW > 0 {
							end += listGap + listW
						}
						return end
					}
					if ends(size, listPx) > limit {
						t.Errorf("%v: %q%s at %d px with its list at %d px ends at %d, past %d", g.Layout, temp, mark, size, listPx, ends(size, listPx), limit)
					}
					if listPx < layout.MaxMinPx && ends(layout.MinReadingPx, listPx+1) <= limit {
						t.Errorf("%v: %q%s's list shrank to %d px with the temperature at %d", g.Layout, temp, mark, listPx, size)
					}
					if size < layout.TemperaturePx && listPx == layout.MaxMinPx && ends(size+1, listPx) <= limit {
						t.Errorf("%v: %q%s shrank to %d px though %d fits", g.Layout, temp, mark, size, size+1)
					}
				}
			}
		}
	}
}

// TestTheBandSitsBesideTheUVIndex holds the UV row as one row: "UV" in
// black, then a single badge holding the index and the band, "0: Low",
// with no row of the band's own (FR-010 amendment 4).
func TestTheBandSitsBesideTheUVIndex(t *testing.T) {
	rows := listRows(application.WeatherView{Max: "9°", Min: "7°", UVIndex: "0", UVBand: domain.UVLow})
	if len(rows) != 3 {
		t.Fatalf("%d rows, want Max, Min and UV", len(rows))
	}
	if uv := rows[2]; uv.text != "UV" || uv.col != theme.Black || uv.badge != "0: Low" {
		t.Errorf("the UV row is %+v", uv)
	}
}

// TestTheListFitsItsPanel draws each list's rows at the size the widest
// temperature leaves it, ending where the icon allows: every row stays
// inside the current conditions panel, clear of the next and clear of the
// widest condition's name; the readings and the condition fit the panel
// too.
func TestTheListFitsItsPanel(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		r := g.Current
		inside := r.Inset(layout.Border)
		condAscent, condDescent := c.TextHeight(layout.ConditionPx, false)
		condHalf := c.TextWidth(widestCondition(c), layout.ConditionPx, false) / 2
		condition := image.Rect(r.Min.X+conditionX(r)-r.Min.X-condHalf, r.Min.Y+conditionY-condAscent,
			r.Min.X+conditionX(r)-r.Min.X+condHalf, r.Min.Y+conditionY+condDescent)
		for _, rows := range listCases() {
			_, listPx := c.currentSizes(r, "104", application.TemperatureUnit(domain.Imperial), rows, beforeIcon(r))
			ascent, descent := c.TextHeight(listPx, false)
			x := beforeIcon(r) - c.listWidth(rows, listPx)
			var last image.Rectangle
			for i, row := range rows {
				y := r.Min.Y + listTopY + i*listStep
				box := image.Rect(x, y-ascent, x+c.rowWidth(row, listPx), y+descent)
				if row.badge != "" {
					pill := c.pillAt(x, y, row.badge, listPx)
					box.Min.Y, box.Max.Y = pill.Min.Y, pill.Max.Y
				}
				if box.Overlaps(condition) {
					t.Errorf("%v: row %q %v meets the condition %v", g.Layout, row.text, box, condition)
				}
				if !box.In(inside) {
					t.Errorf("%v: row %q %v leaves the panel %v", g.Layout, row.text, box, inside)
				}
				if i > 0 && box.Min.Y <= last.Max.Y {
					t.Errorf("%v: row %q from %d meets the row above ending %d", g.Layout, row.text, box.Min.Y, last.Max.Y)
				}
				last = box
			}
		}
		_, readingDescent := c.TextHeight(layout.ConditionPx, false)
		for name, baseline := range map[string]int{"pressure": pressureY, "condition": conditionY} {
			if foot := r.Min.Y + baseline + readingDescent; foot >= inside.Max.Y {
				t.Errorf("%v: the %s ends at %d, past the panel's %d", g.Layout, name, foot, inside.Max.Y)
			}
		}
	}
}

// TestWeatherIconsStayWithinTheirReach draws every condition's icon by day
// and by night; it finds nothing of it farther left of its centre than
// iconReach, which the temperature keeps clear of.
func TestWeatherIconsStayWithinTheirReach(t *testing.T) {
	p := painter(t)
	const size = 4 * iconReach
	mid := size / 2
	white := color.RGBAModel.Convert(theme.White)
	// ConditionThunder is the last condition the domain declares.
	for cond := domain.ConditionUnknown; cond <= domain.ConditionThunder; cond++ {
		for _, day := range []bool{true, false} {
			c := frame{Canvas: canvas.NewWhite(p.fonts, size, size), p: p}
			c.weather(cond, day, float64(mid), float64(mid), 1)
			for y := 0; y < size; y++ {
				for x := 0; x < mid-iconReach; x++ {
					if c.Img.At(x, y) != white {
						t.Fatalf("%s (day %v) reaches %d px left of its centre, past %d", cond, day, mid-x, iconReach)
					}
				}
			}
		}
	}
}

// TestTheChartsKeysNameBothAndKeepApart checks, in both layouts, that the
// line's key at the plot's left and the bars' key at its right leave at
// least legendGap between them (FR-013 amendment 1).
func TestTheChartsKeysNameBothAndKeepApart(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		r := g.Chart
		rainStart := rainKeyEnd(r) - c.StyledWidth(rainLegend, layout.ScalePx, scaleStyle)
		for _, u := range domain.AllUnits() {
			lineEnd := r.Min.X + plotLeft + c.StyledWidth(application.TemperatureLegend(u), layout.ScalePx, scaleStyle)
			if rainStart-lineEnd < legendGap {
				t.Errorf("%v, %v: the line's key ends at %d, %d px from the bars' key at %d", g.Layout, u, lineEnd, rainStart-lineEnd, rainStart)
			}
		}
	}
}

// coldestAxis is colder than any temperature recorded in the UK, so a label
// for it is the widest the axis is likely to draw; it reads the same in
// Celsius and Fahrenheit.
const coldestAxis = -40

// TestTheChartsSideNamesItsUnitsInsideItsMargin checks, in both layouts,
// that the widest temperature label and "Time" fit between the panel's
// border and the plot, "Time" ending before the plot starts (FR-013
// amendment 1).
func TestTheChartsSideNamesItsUnitsInsideItsMargin(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		r := g.Chart
		for _, s := range []string{application.AxisLabel(coldestAxis, domain.Metric), application.AxisLabel(coldestAxis, domain.Imperial), timeLegend} {
			// The scale is in its own style and size; "Time" is the hour labels'.
			st, px := scaleStyle, layout.ScalePx
			if s == timeLegend {
				st, px = canvas.Sans, layout.HourPx
			}
			end := axisLabelX
			if s == timeLegend {
				end = timeLegendX
			}
			if start := r.Min.X + end - c.StyledWidth(s, px, st); start <= r.Min.X+layout.Border {
				t.Errorf("%v: %q starts at %d, on the border ending %d", g.Layout, s, start, r.Min.X+layout.Border)
			}
		}
		if axisLabelX >= plotLeft {
			t.Errorf("%v: the margin's labels end at %d, inside the plot from %d", g.Layout, axisLabelX, plotLeft)
		}
	}
}

// TestMidnightIsLabelledClearOfTime checks midnight's label, the first
// hour's, is drawn in both layouts and starts hourLabelGap after "Time",
// while a label too wide to keep that gap is left off (FR-013 amendment 6).
func TestMidnightIsLabelledClearOfTime(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		r := g.Chart
		left := float64(r.Min.X + plotLeft)
		step := float64(r.Max.X-plotRight-r.Min.X-plotLeft) / float64(application.OutlookHours)
		if !c.clearOfTime("00:00", left+step/2, left) {
			t.Errorf("%v: midnight's label is left off", g.Layout)
		}
		half := float64(c.TextWidth("00:00", layout.HourPx, false)) / 2
		if gap := left + step/2 - half - (float64(r.Min.X) + timeLegendX); gap < hourLabelGap {
			t.Errorf("%v: midnight's label starts %.0f px after Time", g.Layout, gap)
		}
		if c.clearOfTime("00:00:00:00", left+step/2, left) {
			t.Errorf("%v: a label too wide for the gap is drawn", g.Layout)
		}
	}
}

// TestTheLineIsDrawnInItsKeysColour paints the sample dashboard and counts
// the plot's pixels in the key's colour: a line that crosses the plot in it
// leaves at least one per column, where a line in other colours leaves next
// to none (FR-013 amendment 2).
func TestTheLineIsDrawnInItsKeysColour(t *testing.T) {
	p := painter(t)
	v := application.ComposeView(sampleSettings(), surface.Landscape, sampleSnapshot(1, false), domain.Battery{}, nil, sampleAt)
	img := p.Dashboard(v)
	g := layout.Landscape
	r := g.Chart
	plot := image.Rectangle{
		Min: g.OnScreen(image.Pt(r.Min.X+plotLeft, r.Min.Y+plotTop)),
		Max: g.OnScreen(image.Pt(r.Max.X-plotRight, r.Max.Y-plotBottomUp)),
	}
	key := color.RGBAModel.Convert(theme.TemperatureLine)
	n := 0
	for y := plot.Min.Y; y < plot.Max.Y; y++ {
		for x := plot.Min.X; x < plot.Max.X; x++ {
			if img.At(x, y) == key {
				n++
			}
		}
	}
	if n < plot.Dx() {
		t.Errorf("%d pixels of the plot are the key's colour; a line across it leaves at least %d", n, plot.Dx())
	}
}
