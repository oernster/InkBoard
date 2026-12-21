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

// TestTheTemperatureAndItsListClearTheWeatherIcon holds the temperature,
// its unit and the list after it short of the weather icon and of the
// widest condition's name, in both layouts and units, with cold and hot
// temperatures and every list; the temperature shrinks only as far as it
// must (FR-010 amendment 3).
func TestTheTemperatureAndItsListClearTheWeatherIcon(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		r := g.Current
		limit := c.beforeIcon(r, widestCondition(c))
		// The limit, worked out apart from beforeIcon: short of the icon and
		// of the widest condition's name, centred under it.
		named := conditionX(r) - c.TextWidth(widestCondition(c), layout.ConditionPx, false)/2
		if limit+iconClearance > min(iconLeft(r), named) {
			t.Errorf("%v: the list may reach %d, into the icon at %d or the condition at %d", g.Layout, limit, iconLeft(r), named)
		}
		for _, u := range domain.AllUnits() {
			mark := application.TemperatureUnit(u)
			for _, rows := range listCases() {
				listW := c.listWidth(rows)
				for _, temp := range []string{"-5", "-20", "-50", "104", "7", "35"} {
					size := c.temperatureSize(r, temp, mark, listW, limit)
					ends := func(px int) int {
						end := r.Min.X + tempX + c.TextWidth(temp, px, true) + unitGap + c.TextWidth(mark, unitSize(px), false)
						if listW > 0 {
							end += listGap + listW
						}
						return end
					}
					if ends(size) > limit {
						t.Errorf("%v: %q%s at %d px with its list ends at %d, past %d", g.Layout, temp, mark, size, ends(size), limit)
					}
					if size < layout.TemperaturePx && ends(size+1) <= limit {
						t.Errorf("%v: %q%s shrank to %d px though %d fits", g.Layout, temp, mark, size, size+1)
					}
				}
			}
		}
	}
}

// TestTheListFitsItsPanel draws each list's rows from the widest place they
// can start: every row stays inside the current conditions panel, clear of
// the next, with both badges one height; the readings and the condition fit
// the panel too.
func TestTheListFitsItsPanel(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		r := g.Current
		inside := r.Inset(layout.Border)
		ascent, descent := c.TextHeight(layout.MaxMinPx, false)
		for _, rows := range listCases() {
			x := c.beforeIcon(r, widestCondition(c)) - c.listWidth(rows)
			var last image.Rectangle
			for i, row := range rows {
				y := r.Min.Y + listTopY + i*listStep
				box := image.Rect(x, y-ascent, x+c.rowWidth(row), y+descent)
				if row.pill {
					box = c.pillAt(x, y, row.text)
					box.Max.X = x + c.rowWidth(row)
					if box.Dy() != c.pillAt(0, 0, labelUV).Dy() {
						t.Errorf("%v: %q's badge is %d high", g.Layout, row.text, box.Dy())
					}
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
