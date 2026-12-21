package paint

import (
	"math"
	"slices"
	"testing"

	"inkboard/internal/application"
	"inkboard/internal/ui/layout"

	"remarkablepro-common/ui/canvas"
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
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Chart
		end := r.Max.X - plotRight + rainLabelGap + c.TextWidth(widest, layout.AxisPx, false)
		if limit := rainKeyEnd(r); end > limit {
			t.Errorf("%v: %q ends at %d, past %d", g.Layout, widest, end, limit)
		}
	}
}

// TestHourLabelsNeverRunTogether lays an outlook labelled every third hour
// across both layouts' plots: the labels drawn keep at least hourLabelGap
// apart; landscape draws every label over the plot, portrait (narrowed by
// the rain scale) leaves some off.
func TestHourLabelsNeverRunTogether(t *testing.T) {
	hours := make([]application.HourView, application.OutlookHours)
	for i := range hours {
		if i%application.OutlookLabelStep == 0 {
			hours[i].Label = "00:00"
		}
	}
	for _, g := range layouts {
		p := painterIn(t, g)
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Chart
		left := float64(r.Min.X + plotLeft)
		step := float64(r.Max.X-plotRight-r.Min.X-plotLeft) / float64(application.OutlookHours)
		half := float64(c.TextWidth("00:00", layout.AxisPx, false)) / 2
		lastEnd, drawn, over := math.Inf(-1), 0, 0
		for i, ok := range c.hourLabelsShown(hours, left, step) {
			x := left + step*(float64(i)+0.5)
			if hours[i].Label != "" && c.overPlot(hours[i].Label, x, left) {
				over++
			}
			if !ok {
				continue
			}
			if x-half-lastEnd < hourLabelGap {
				t.Errorf("%v: label %d starts %.0f px after the last", g.Layout, i, x-half-lastEnd)
			}
			lastEnd = x + half
			drawn++
		}
		if g.Layout == layout.Landscape.Layout && drawn != over {
			t.Errorf("landscape drew %d of %d labels", drawn, over)
		}
		if g.Layout == layout.Portrait.Layout && (drawn == 0 || drawn == over) {
			t.Errorf("portrait drew %d of %d labels", drawn, over)
		}
	}
}
