package application

import (
	"errors"
	"strings"
	"testing"
	"time"

	"inkboard/internal/domain"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"
)

// Morning of 2026-12-21 in a UTC+1 stand-in zone, so local and UTC differ.
var (
	plusOne = time.FixedZone("TEST", int(time.Hour/time.Second))
	viewNow = time.Date(2026, 12, 21, 9, 30, 0, 0, time.UTC)
)

func viewSettings() domain.Settings {
	s := testSettings()
	s.Zone = plusOne
	return s
}

func localMidnight(day int) time.Time {
	return time.Date(2026, 12, day, 0, 0, 0, 0, plusOne)
}

func sampleWeather() domain.Weather {
	w := domain.Weather{Current: domain.Current{
		TemperatureC: 7.4, Code: 2, IsDay: true, WindKmh: 18.2, WindFromDegrees: 225,
		HumidityPercent: 81.6, PressureHPa: 1012.4,
	}}
	for d := 20; d <= 28; d++ {
		w.Days = append(w.Days, domain.Day{
			Date: localMidnight(d), MaxC: float64(d - 12), MinC: -0.4, Code: 61,
			Sunrise: time.Date(2026, 12, d, 8, 3, 0, 0, time.UTC), Sunset: time.Date(2026, 12, d, 15, 53, 0, 0, time.UTC),
			UVMax: 0.6, MoonPhase: 0.4,
		})
	}
	// From two hours before local midnight, so yesterday's last hours are
	// there to be left out of today's outlook.
	start := localMidnight(21).Add(-2 * time.Hour)
	for h := 0; h < 30; h++ {
		w.Hours = append(w.Hours, domain.Hour{Time: start.Add(time.Duration(h) * time.Hour), TemperatureC: float64(h), RainChancePercent: h})
	}
	return w
}

func fullSnapshot(at time.Time) domain.Snapshot {
	return domain.Snapshot{
		Weather:  domain.Fresh(sampleWeather(), at),
		Air:      domain.Fresh(domain.AirQuality{EAQI: 30, PM25: 4.14, PM10: 6, NitrogenDioxide: 12, SulphurDioxide: 1.25}, at),
		Warnings: domain.Fresh([]domain.Warning{{Level: domain.WarningAmber, Title: "wind"}}, at),
		News:     domain.Fresh([]news.Headline{{Title: "h"}}, at),
	}
}

func TestComposeViewFormatsEveryPanel(t *testing.T) {
	t.Parallel()
	v := ComposeView(viewSettings(), surface.Landscape, fullSnapshot(viewNow), domain.Battery{Percent: 97, Charging: true}, nil, viewNow)

	checks := map[string][2]string{
		"date":     {v.Date, "Monday 21 December 2026"},
		"place":    {v.PlaceName, "Sample Town"},
		"temp":     {v.Weather.Temperature, "7"},
		"max":      {v.Weather.Max, "9°"},
		"min":      {v.Weather.Min, "0°"},
		"sunrise":  {v.Weather.Sunrise, "09:03"},
		"sunset":   {v.Weather.Sunset, "16:53"},
		"wind":     {v.Weather.Wind, "18"},
		"windUnit": {v.Weather.WindUnit, "km/h"},
		"unit":     {v.Weather.TemperatureUnit, "°C"},
		"legend":   {v.Weather.TemperatureLegend, "line: temperature (°C)"},
		"humidity": {v.Weather.Humidity, "82"},
		"pressure": {v.Weather.Pressure, "1012 hPa"},
		"uv":       {v.Weather.UVIndex, "1"},
		"pm25":     {v.Air.PM25, "4.1"},
		"so2":      {v.Air.SO2, "1.2"},
		"updated":  {v.Updated, "Updated 10:30"},
		"feed":     {v.News.Feed, "Sample News"},
		"battery":  {v.Battery.Text, "97%"},
		"credits":  {v.Credits, CreditsPrefix + WarningCredit + ", Sample News"},
	}
	for name, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", name, c[0], c[1])
		}
	}
	if v.Weather.WindTowards != 45 || v.Weather.Condition != domain.ConditionPartlyCloudy || v.Weather.Moon != domain.MoonWaxingGibbous {
		t.Errorf("weather view %+v", v.Weather)
	}
	if v.Air.Band != domain.AirFair || len(v.Warnings) != 1 || len(v.News.Headlines) != 1 {
		t.Errorf("air %+v warnings %v news %+v", v.Air, v.Warnings, v.News)
	}
	if !v.Battery.Known || !v.Battery.Charging || v.Battery.Low || v.Battery.Fraction != 0.97 {
		t.Errorf("battery %+v", v.Battery)
	}
	if v.Stale || v.Weather.Stale || v.Air.Stale || v.News.Stale || v.WarningsStale {
		t.Error("fresh data reported stale")
	}
}

// TestTheOutlookIsTheLocalDay composes the view half an hour after local
// midnight, while UTC is still on the day before: the outlook holds the
// new local day's hours, from its midnight (FR-013 amendment 6).
func TestTheOutlookIsTheLocalDay(t *testing.T) {
	t.Parallel()
	// In UTC, as a clock reading need not carry the dashboard's zone.
	justAfter := localMidnight(22).Add(30 * time.Minute).UTC()
	v := ComposeView(viewSettings(), surface.Landscape, fullSnapshot(justAfter), domain.Battery{}, nil, justAfter)
	if len(v.Weather.Hours) == 0 || v.Weather.Hours[0].Label != "00:00" || len(v.Weather.Hours) >= OutlookHours {
		t.Errorf("outlook just after local midnight: %+v", v.Weather.Hours)
	}
}

func TestComposeViewForecastStartsTomorrowAndOutlookAtMidnight(t *testing.T) {
	t.Parallel()
	v := ComposeView(viewSettings(), surface.Landscape, fullSnapshot(viewNow), domain.Battery{}, nil, viewNow)
	if len(v.Weather.Days) != ForecastDays || v.Weather.Days[0].Name != "Tue" || v.Weather.Days[0].Max != "10°C" || v.Weather.Days[0].Min != "0°C" {
		t.Errorf("days %+v", v.Weather.Days)
	}
	if len(v.Weather.Hours) != OutlookHours || v.Weather.Hours[0].Temperature != 2 {
		t.Fatalf("outlook must start at local midnight and hold %d hours: %+v", OutlookHours, v.Weather.Hours)
	}
	// The outlook runs from 00:00 to 23:00 local, though it is 10:30 local.
	if h := v.Weather.Hours[0]; h.Label != "00:00" || h.Hour != 0 {
		t.Errorf("first hour %+v", h)
	}
	if h := v.Weather.Hours[OutlookHours-1]; h.Label != "23:00" || h.Hour != 23 {
		t.Errorf("last hour %+v", h)
	}
}

func TestTemperatureAxisSpansTheOutlook(t *testing.T) {
	t.Parallel()
	labels := func(ticks []AxisTick) string {
		var out []string
		for _, tk := range ticks {
			out = append(out, tk.Label)
		}
		return strings.Join(out, " ")
	}
	wide := ComposeView(viewSettings(), surface.Landscape, fullSnapshot(viewNow), domain.Battery{}, nil, viewNow).Weather.Axis
	if got := labels(wide); got != "0°C 7°C 14°C 21°C 28°C" {
		t.Errorf("2 to 25 degrees: %s", got)
	}
	narrow := temperatureAxis(domain.Metric, []HourView{{Temperature: 3.4}, {Temperature: -0.2}})
	// -1 to 3 would leave 3.4 above the top line, so the step widens to 2.
	if got := labels(narrow); got != "-2°C 0°C 2°C 4°C 6°C" {
		t.Errorf("narrow: %s", got)
	}
	if temperatureAxis(domain.Metric, nil) != nil {
		t.Error("no hours must give no axis")
	}
}

func TestComposeViewWithoutTodayInTheForecast(t *testing.T) {
	t.Parallel()
	snap := fullSnapshot(viewNow)
	snap.Weather.Value.Days = snap.Weather.Value.Days[:1]
	v := ComposeView(viewSettings(), surface.Landscape, snap, domain.Battery{}, nil, viewNow)
	if v.Weather.Max != "" || v.Weather.Sunrise != "" || len(v.Weather.Days) != 0 {
		t.Errorf("no entry for today must leave today's fields empty: %+v", v.Weather)
	}
}

func TestComposeViewEmptySnapshotAndUnknownBattery(t *testing.T) {
	t.Parallel()
	v := ComposeView(viewSettings(), surface.Landscape, domain.Snapshot{}, domain.Battery{}, errors.New("no gauge"), viewNow)
	if v.Weather.HasData || v.Air.HasData || v.News.HasData {
		t.Error("empty snapshot shows data")
	}
	if v.Updated != NotUpdated || v.Battery.Known || v.Battery.Text != unknownBattery {
		t.Errorf("updated %q battery %+v", v.Updated, v.Battery)
	}
}

func TestComposeViewShowsTheLayoutsOwnNumberOfHeadlines(t *testing.T) {
	t.Parallel()
	hs := make([]news.Headline, domain.MaxHeadlines)
	snap := domain.Snapshot{News: domain.Fresh(hs, viewNow)}
	s := viewSettings()
	if got := len(ComposeView(s, surface.Landscape, snap, domain.Battery{}, nil, viewNow).News.Headlines); got != s.HeadlineCount {
		t.Errorf("landscape shows %d, want the owner's %d", got, s.HeadlineCount)
	}
	if got := len(ComposeView(s, surface.Portrait, snap, domain.Battery{}, nil, viewNow).News.Headlines); got != domain.MaxHeadlines {
		t.Errorf("portrait shows %d, want all %d kept", got, domain.MaxHeadlines)
	}
	snap.News = domain.Fresh(hs[:1], viewNow)
	if got := len(ComposeView(s, surface.Landscape, snap, domain.Battery{}, nil, viewNow).News.Headlines); got != 1 {
		t.Errorf("fewer kept than the limit shows %d, want 1", got)
	}
}

func TestComposeViewMarksStaleAndLowBattery(t *testing.T) {
	t.Parallel()
	later := viewNow.Add(time.Hour)
	v := ComposeView(viewSettings(), surface.Landscape, fullSnapshot(viewNow), domain.Battery{Percent: 15}, nil, later)
	if !v.Stale || !v.Weather.Stale || !v.Air.Stale || !v.News.Stale || !v.WarningsStale {
		t.Error("hour-old data with a 15-minute interval must be stale")
	}
	if !v.Battery.Low {
		t.Error("15% against a 20% threshold must be low")
	}
}
