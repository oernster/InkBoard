package paint

import (
	"image/color"
	"testing"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/theme"
)

// TestBatteryColourBands holds FR-021 amendment 4 with a low threshold of
// 20: green from 70, yellow down to 20, red below.
func TestBatteryColourBands(t *testing.T) {
	const low = 20
	for _, c := range []struct {
		percent int
		want    color.RGBA
	}{{100, theme.Green}, {70, theme.Green}, {69, theme.Yellow}, {20, theme.Yellow}, {19, theme.Red}, {0, theme.Red}} {
		b := domain.Battery{Percent: c.percent}
		v := application.BatteryView{Known: true, Low: b.Low(low), Good: b.Good()}
		if got := batteryColour(v); got != c.want {
			t.Errorf("%d%%: %v, want %v", c.percent, got, c.want)
		}
	}
}
