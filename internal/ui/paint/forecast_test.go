package paint

import (
	"testing"

	"inkboard/internal/application"
	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"

	"remarkablepro-common/testkit"
)

// TestForecastTemperaturesFitWithTheirUnits holds the forecast row with each
// value carrying its unit (FR-015 amendment 1): the widest likely values
// in either system fit at no less than DayTempMinPx, side by side between
// a column's middle and its edge in landscape, stacked across the narrow
// column beside portrait's air quality (FR-015 amendment 2); values that
// fit stay at DayTempPx side by side. A stacked pair stays inside the panel,
// below the day's name.
func TestForecastTemperaturesFitWithTheirUnits(t *testing.T) {
	wide := []application.DayView{{Max: "104°F", Min: "-10°F"}, {Max: "-12°C", Min: "-20°C"}}
	narrow := []application.DayView{{Max: "8°", Min: "2°"}}
	for _, g := range layouts {
		p := painterIn(t, g)
		c := p.newFrame()
		left, colW := forecastColumns(g.Forecast)
		if right := left + colW*application.ForecastDays; left <= g.Forecast.Min.X+layout.Border || right >= g.Forecast.Max.X-layout.Border {
			t.Errorf("%v: columns %d to %d reach the border of %v", g.Layout, left, right, g.Forecast)
		}
		size, stacked := c.dayTemps(wide, colW)
		if stacked != (g.Layout == layout.Portrait.Layout) {
			t.Errorf("%v: stacked %v", g.Layout, stacked)
		}
		room := colW/2 - dayTempGap - dayTempEdge
		if stacked {
			room = colW - 2*dayTempEdge
			r := g.Forecast
			ascent, descent := c.TextHeight(size, false)
			_, nameDescent := c.TextHeight(layout.DayNamePx, false)
			tempY := r.Max.Y - dayTempUp
			if top := tempY - stackStep(size) - ascent; top <= r.Min.Y+dayNameY+nameDescent {
				t.Errorf("%v: the stacked maximum's top %d meets the day name", g.Layout, top)
			}
			if foot := tempY + descent; foot >= r.Max.Y-layout.Border {
				t.Errorf("%v: the stacked minimum ends at %d, past the panel", g.Layout, foot)
			}
		}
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
		if got, stacked := c.dayTemps(narrow, colW); got != layout.DayTempPx || stacked {
			t.Errorf("%v: values that fit drawn at %d px, stacked %v; want %d side by side", g.Layout, got, stacked, layout.DayTempPx)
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
