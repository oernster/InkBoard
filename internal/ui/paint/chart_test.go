package paint

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"

	"inkboard/internal/application"
	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"
	"inkboard/internal/ui/theme"

	"remarkablepro-common/domain/surface"
)

// TestTheRainScaleLabelsTheLinesTheBarsReach holds the rain scale (FR-013
// amendment 3): with a certain chance filling half the plot, the bottom
// three of the five lines read 0%, 50% and 100%, the two above none.
func TestTheRainScaleLabelsTheLinesTheBarsReach(t *testing.T) {
	t.Parallel()
	var got []string
	for i := 0; i < application.AxisTicks; i++ {
		if label, ok := rainLabel(i, application.AxisTicks); ok {
			got = append(got, label)
		}
	}
	if want := []string{"0%", "50%", "100%"}; !slices.Equal(got, want) {
		t.Errorf("rain scale %q, want %q", got, want)
	}
}

// TestTheRainScaleFitsTheRightMargin checks, in both layouts, that the widest
// rain label starts rainLabelGap after the plot and ends inside the panel's
// border by the same room the temperature's keep from it on the left.
func TestTheRainScaleFitsTheRightMargin(t *testing.T) {
	widest, _ := rainLabel(application.AxisTicks/2, application.AxisTicks)
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		r := g.Chart
		end := r.Max.X - plotRight + rainLabelGap + c.StyledWidth(widest, layout.ScalePx, scaleStyle)
		if limit := rainKeyEnd(r); end > limit {
			t.Errorf("%v: %q ends at %d, past %d", g.Layout, widest, end, limit)
		}
	}
}

// TestHourLabelsAreEvenAndAsManyAsFit lays a day's outlook, every hour
// labelled with the widest clock time, across both layouts' plots: the
// labels drawn fall every n-th clock hour and keep at least hourLabelGap
// apart, while every smaller spacing dividing a day would run two together
// (FR-013 amendment 5). Measured with HourPx: every two hours in both
// layouts, portrait's chart spanning its width (FR-044 amendment 1).
func TestHourLabelsAreEvenAndAsManyAsFit(t *testing.T) {
	const firstHour = 14
	hours := make([]application.HourView, application.OutlookHours)
	for i := range hours {
		hours[i] = application.HourView{Label: "00:00", Hour: (firstHour + i) % hoursPerDay}
	}
	want := map[surface.Layout]int{layout.Landscape.Layout: 2, layout.Portrait.Layout: 2}
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		r := g.Chart
		left := float64(r.Min.X + plotLeft)
		step := float64(r.Max.X-plotRight-r.Min.X-plotLeft) / float64(application.OutlookHours)
		half := float64(c.TextWidth("00:00", layout.HourPx, false)) / 2
		shown, every := c.hourLabelsShown(hours, left, step)
		if every != want[g.Layout] {
			t.Errorf("%v: labels every %d hours, want %d", g.Layout, every, want[g.Layout])
		}
		lastEnd, drawn := math.Inf(-1), 0
		for i, ok := range shown {
			if !ok {
				continue
			}
			if hours[i].Hour%every != 0 {
				t.Errorf("%v: label %d at hour %d, off the %d-hour spacing", g.Layout, i, hours[i].Hour, every)
			}
			x := left + step*(float64(i)+0.5)
			if x-half-lastEnd < hourLabelGap {
				t.Errorf("%v: label %d starts %.0f px after the last", g.Layout, i, x-half-lastEnd)
			}
			lastEnd = x + half
			drawn++
		}
		if drawn < application.OutlookHours/every-1 {
			t.Errorf("%v: drew %d labels every %d hours", g.Layout, drawn, every)
		}
		for _, smaller := range labelSpacings() {
			if smaller >= every {
				break
			}
			if _, fits := c.hoursApart(hours, left, step, smaller); fits {
				t.Errorf("%v: every %d hours would fit, yet labels every %d", g.Layout, smaller, every)
			}
		}
	}
}

// TestTheScalesAndKeysAreTheirMeasuresColours draws the sample dashboard in
// both layouts: every pixel of the temperature's scale and key that is not
// white is exactly the line's colour; of the rain's scale and key, the
// bars' colour. No lighter blended edge (FR-013 amendment 4).
func TestTheScalesAndKeysAreTheirMeasuresColours(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		v := application.ComposeView(sampleSettings(), g.Layout, sampleSnapshot(1, false), domain.Battery{}, nil, sampleAt)
		img := p.Dashboard(v)
		c := p.newFrame()
		r := g.Chart
		ascent, descent := c.TextHeight(layout.ScalePx, true)
		// box is the panel-unit box around text of width w ending or starting at x on baseline y.
		box := func(x0, x1, y int) image.Rectangle {
			return image.Rectangle{Min: g.OnScreen(image.Pt(x0, y-ascent)), Max: g.OnScreen(image.Pt(x1, y+descent))}.Canon()
		}
		keyY := r.Max.Y - legendUp
		tempKey := v.Weather.TemperatureLegend
		top := v.Weather.Axis[len(v.Weather.Axis)-1]
		topY := r.Min.Y + plotTop + axisLabelUp
		hundred, _ := rainLabel(application.AxisTicks/2, application.AxisTicks)
		for name, want := range map[string]struct {
			at  image.Rectangle
			col color.Color
		}{
			"temperature key":  {box(r.Min.X+plotLeft, r.Min.X+plotLeft+c.StyledWidth(tempKey, layout.ScalePx, scaleStyle), keyY), theme.TemperatureLine},
			"top of the scale": {box(r.Min.X+axisLabelX-c.StyledWidth(top.Label, layout.ScalePx, scaleStyle), r.Min.X+axisLabelX, topY), theme.TemperatureLine},
			"rain key":         {box(rainKeyEnd(r)-c.StyledWidth(rainLegend, layout.ScalePx, scaleStyle), rainKeyEnd(r), keyY), theme.RainBar},
			"rain scale":       {box(r.Max.X-plotRight+rainLabelGap, rainKeyEnd(r), r.Max.Y-plotBottomUp+axisLabelUp), theme.RainBar},
		} {
			exact, other := 0, 0
			wantRGBA := color.RGBAModel.Convert(want.col)
			white := color.RGBAModel.Convert(theme.White)
			for y := want.at.Min.Y; y < want.at.Max.Y; y++ {
				for x := want.at.Min.X; x < want.at.Max.X; x++ {
					switch px := img.At(x, y); px {
					case wantRGBA:
						exact++
					case white:
					default:
						other++
					}
				}
			}
			if exact == 0 || other != 0 {
				t.Errorf("%v %s (%q region %v): %d pixels exactly its colour, %d of another", g.Layout, name, hundred, want.at, exact, other)
			}
		}
	}
}
