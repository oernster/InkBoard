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

// TestTheTemperatureClearsTheWeatherIcon holds the temperature and its unit
// clear of the widest weather icon in both layouts, a cold "-20" included,
// without shrinking a temperature that already fits.
func TestTheTemperatureClearsTheWeatherIcon(t *testing.T) {
	fits := []string{"7", "35"}
	for _, g := range layouts {
		p := painterIn(t, g)
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Current
		for _, u := range domain.AllUnits() {
			mark := application.TemperatureUnit(u)
			unit := c.TextWidth(mark, layout.UnitPx, false)
			for _, temp := range append([]string{"-5", "-20", "-50", "104"}, fits...) {
				size := c.temperatureSize(r, temp, mark)
				end := r.Min.X + tempX + c.TextWidth(temp, size, true) + unitGap + unit
				if end+iconClearance > iconLeft(r) {
					t.Errorf("%v: %q%s at %d px ends at %d, into the icon at %d", r, temp, mark, size, end, iconLeft(r))
				}
			}
		}
		if g.Current == layout.Landscape.Current {
			for _, temp := range fits {
				if size := c.temperatureSize(r, temp, application.TemperatureUnit(domain.Metric)); size != layout.TemperaturePx {
					t.Errorf("%q shrank to %d px though it fits at %d", temp, size, layout.TemperaturePx)
				}
			}
		}
	}
}

// TestTheUVRowFitsItsPanel puts the UV row after the widest maximum and
// minimum (then after none) with every band: the row stays inside the
// current conditions panel, its band's badge follows the index, it sits
// below the pressure and the condition ends above both it and the maximum.
func TestTheUVRowFitsItsPanel(t *testing.T) {
	const index = "11"
	for _, g := range layouts {
		p := painterIn(t, g)
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Current
		inside := image.Rect(r.Min.X+layout.Border, r.Min.Y+layout.Border, r.Max.X-placeInset, r.Max.Y-layout.Border)
		ascent, descent := c.TextHeight(layout.MaxMinPx, false)
		y := r.Min.Y + maxMinY
		conditionFoot := r.Min.Y + conditionY + descent
		if top := y - ascent; conditionFoot >= top {
			t.Errorf("%v: the condition ends at %d, into the maximum from %d", r, conditionFoot, top)
		}
		for _, mm := range [][2]string{{"-20°", "-30°"}, {"", ""}} {
			for b := domain.UVLow; b <= domain.UVExtreme; b++ {
				badge, indexX, named := c.uvRow(c.uvStart(mm[0], mm[1], r), y, index, b.String())
				row := badge.Union(named)
				if !row.In(inside) {
					t.Errorf("%v, %q: row %v is not inside %v", r, b, row, inside)
				}
				if after := indexX + c.TextWidth(index, layout.MaxMinPx, false); named.Min.X <= after {
					t.Errorf("%v, %q: badge starts at %d, on the index ending %d", r, b, named.Min.X, after)
				}
				if foot := r.Min.Y + pressureY + descent; row.Min.Y <= foot {
					t.Errorf("%v, %q: row top %d reaches the pressure ending %d", r, b, row.Min.Y, foot)
				}
				if badge.Min.Y != named.Min.Y || badge.Dy() != named.Dy() {
					t.Errorf("%v, %q: the UV badge %v and the band's %v differ in height or top", r, b, badge, named)
				}
				if row.Min.Y <= conditionFoot {
					t.Errorf("%v, %q: row top %d reaches the condition ending %d", r, b, row.Min.Y, conditionFoot)
				}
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
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Chart
		rainStart := rainKeyEnd(r) - c.StyledWidth(rainLegend, layout.AxisPx, scaleStyle)
		for _, u := range domain.AllUnits() {
			lineEnd := r.Min.X + plotLeft + c.StyledWidth(application.TemperatureLegend(u), layout.AxisPx, scaleStyle)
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
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Chart
		for _, s := range []string{application.AxisLabel(coldestAxis, domain.Metric), application.AxisLabel(coldestAxis, domain.Imperial), timeLegend} {
			// The scale is in its own style; "Time" beside the hour labels is not.
			st := scaleStyle
			if s == timeLegend {
				st = canvas.Sans
			}
			if start := r.Min.X + axisLabelX - c.StyledWidth(s, layout.AxisPx, st); start <= r.Min.X+layout.Border {
				t.Errorf("%v: %q starts at %d, on the border ending %d", g.Layout, s, start, r.Min.X+layout.Border)
			}
		}
		if axisLabelX >= plotLeft {
			t.Errorf("%v: the margin's labels end at %d, inside the plot from %d", g.Layout, axisLabelX, plotLeft)
		}
	}
}

// TestAnHourLabelReachingTheMarginIsLeftOff checks the first hour's label,
// which reaches into the margin in both layouts, is left off while the
// label three hours on is drawn.
func TestAnHourLabelReachingTheMarginIsLeftOff(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Chart
		left := float64(r.Min.X + plotLeft)
		step := float64(r.Max.X-plotRight-r.Min.X-plotLeft) / float64(application.OutlookHours)
		if c.overPlot("15:00", left+step/2, left) {
			t.Errorf("%v: the first hour's label is drawn into the margin", g.Layout)
		}
		if !c.overPlot("18:00", left+step*(float64(application.OutlookLabelStep)+0.5), left) {
			t.Errorf("%v: the label three hours on is left off", g.Layout)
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
