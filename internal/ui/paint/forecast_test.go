package paint

import (
	"testing"

	"inkboard/internal/application"
	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"

	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
)

// TestForecastTemperaturesFitWithTheirUnits holds the forecast row with each
// value carrying its unit (FR-015 amendment 1): the widest likely values
// in either system fit between a column's middle and its edge, at no less
// than DayTempMinPx, in both layouts; values that fit stay at DayTempPx.
func TestForecastTemperaturesFitWithTheirUnits(t *testing.T) {
	wide := []application.DayView{{Max: "104°F", Min: "-10°F"}, {Max: "-12°C", Min: "-20°C"}}
	narrow := []application.DayView{{Max: "8°", Min: "2°"}}
	for _, g := range layouts {
		p := painterIn(t, g)
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		left, colW := forecastColumns(g.Forecast)
		if right := left + colW*application.ForecastDays; left <= g.Forecast.Min.X+layout.Border || right >= g.Forecast.Max.X-layout.Border {
			t.Errorf("%v: columns %d to %d reach the border of %v", g.Layout, left, right, g.Forecast)
		}
		room := colW/2 - dayTempGap - dayTempEdge
		size := c.dayTempSize(wide, colW)
		if size < layout.DayTempMinPx {
			t.Errorf("%v: shrank to %d px, below %d", g.Layout, size, layout.DayTempMinPx)
		}
		for _, d := range wide {
			for _, s := range []string{d.Max, d.Min} {
				if w := c.TextWidth(s, size, false); w > room {
					t.Errorf("%v: %q at %d px is %d wide, past its room of %d", g.Layout, s, size, w, room)
				}
			}
		}
		if got := c.dayTempSize(narrow, colW); got != layout.DayTempPx {
			t.Errorf("%v: values that fit drawn at %d px, want %d", g.Layout, got, layout.DayTempPx)
		}
	}
}

// TestImperialDashboardsMatchGoldens draws the sample dashboard in imperial
// units in both layouts (FR-054): Fahrenheit, miles an hour and inches of
// mercury, every forecast value with its unit.
func TestImperialDashboardsMatchGoldens(t *testing.T) {
	s := sampleSettings().WithUnits(domain.Imperial)
	for name, g := range map[string]layout.Geometry{"dashboard-imperial": layout.Landscape, "portrait-dashboard-imperial": layout.Portrait} {
		v := application.ComposeView(s, g.Layout, sampleSnapshot(6, true), domain.Battery{Percent: 97, Charging: true}, nil, sampleAt)
		testkit.Golden(t, name, painterIn(t, g).Dashboard(v))
	}
}
