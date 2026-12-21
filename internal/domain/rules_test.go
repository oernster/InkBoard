package domain

import (
	"math"
	"testing"
	"time"

	"remarkablepro-common/domain/freshness"
	"remarkablepro-common/domain/news"
)

func TestConditionForGroupsWMOCodes(t *testing.T) {
	t.Parallel()
	cases := map[int]string{
		0: "Clear", 1: "Mainly clear", 2: "Partly cloudy", 3: "Overcast", 45: "Fog",
		53: "Drizzle", 63: "Rain", 81: "Showers", 75: "Snow", 95: "Thunderstorm", 4: "Unknown",
	}
	for code, want := range cases {
		if got := ConditionFor(code).String(); got != want {
			t.Errorf("code %d = %q, want %q", code, got, want)
		}
	}
}

func TestAirBandBoundariesBelongToTheLowerBand(t *testing.T) {
	t.Parallel()
	cases := []struct {
		eaqi float64
		want string
	}{
		{0, "Good"}, {20, "Good"}, {20.1, "Fair"}, {40, "Fair"}, {59, "Moderate"},
		{80, "Poor"}, {100, "Very poor"}, {100.5, "Extremely poor"},
	}
	for _, c := range cases {
		if got := AirBandFor(c.eaqi).String(); got != c.want {
			t.Errorf("EAQI %v = %q, want %q", c.eaqi, got, c.want)
		}
	}
}

func TestUVBandsFollowWHO(t *testing.T) {
	t.Parallel()
	cases := []struct {
		uv   float64
		want string
	}{
		{-1, "Low"}, {2.4, "Low"}, {2.5, "Moderate"}, {5, "Moderate"}, {7, "High"},
		{10, "Very high"}, {11, "Extreme"},
	}
	for _, c := range cases {
		if got := UVBandFor(c.uv).String(); got != c.want {
			t.Errorf("UV %v = %q, want %q", c.uv, got, c.want)
		}
	}
	if UVIndex(2.5) != 3 {
		t.Errorf("UVIndex(2.5) = %d, want 3", UVIndex(2.5))
	}
}

func TestWindBandsFollowBeaufort(t *testing.T) {
	t.Parallel()
	cases := []struct {
		kmh  float64
		want WindBand
	}{
		{0, WindLight}, {19.9, WindLight}, {20, WindModerate}, {39, WindStrong}, {62, WindGale}, {120, WindGale},
	}
	for _, c := range cases {
		if got := WindBandFor(c.kmh); got != c.want {
			t.Errorf("%v km/h = %d, want %d", c.kmh, got, c.want)
		}
	}
}

func TestWindArrowPointsDownwind(t *testing.T) {
	t.Parallel()
	cases := map[float64]float64{0: 180, 90: 270, 270: 90, 359: 179, -90: 90, -270: 270, 540: 0}
	for from, want := range cases {
		if got := (Current{WindFromDegrees: from}).WindTowardsDegrees(); got != want {
			t.Errorf("from %v = %v, want %v", from, got, want)
		}
	}
}

func TestBatteryLowBelowThreshold(t *testing.T) {
	t.Parallel()
	if !(Battery{Percent: 19}).Low(20) || (Battery{Percent: 20}).Low(20) {
		t.Error("low must be below the threshold, the threshold itself excluded")
	}
}

func TestBatteryGoodFromSeventy(t *testing.T) {
	t.Parallel()
	if !(Battery{Percent: GoodBatteryPercent}).Good() || (Battery{Percent: GoodBatteryPercent - 1}).Good() {
		t.Error("good must start at GoodBatteryPercent itself")
	}
}

func TestMoonPhaseNames(t *testing.T) {
	t.Parallel()
	cases := map[float64]string{
		0: "New moon", 0.125: "Waxing crescent", 0.25: "First quarter", 0.4: "Waxing gibbous",
		0.5: "Full moon", 0.6: "Waning gibbous", 0.75: "Last quarter", 0.875: "Waning crescent",
		0.97: "New moon", 1.25: "First quarter",
	}
	for f, want := range cases {
		if got := MoonPhaseFor(f).String(); got != want {
			t.Errorf("phase %v = %q, want %q", f, got, want)
		}
	}
}

func TestMoonLitFraction(t *testing.T) {
	t.Parallel()
	const tolerance = 1e-9
	cases := []struct {
		f      float64
		lit    float64
		waxing bool
	}{
		{0, 0, true}, {0.25, 0.5, true}, {0.5, 1, false}, {0.75, 0.5, false},
	}
	for _, c := range cases {
		lit, waxing := MoonLit(c.f)
		if math.Abs(lit-c.lit) > tolerance || waxing != c.waxing {
			t.Errorf("MoonLit(%v) = %v %v, want %v %v", c.f, lit, waxing, c.lit, c.waxing)
		}
	}
}

func TestWarningLevelFromTitle(t *testing.T) {
	t.Parallel()
	cases := map[string]WarningLevel{
		"Yellow warning of ice affecting the region": WarningYellow,
		" Amber warning of wind":                     WarningAmber,
		"RED WARNING OF SNOW":                        WarningRed,
		"Flood alert":                                WarningUnknown,
	}
	for title, want := range cases {
		if got := WarningLevelFromTitle(title); got != want {
			t.Errorf("%q = %d, want %d", title, got, want)
		}
	}
}

func TestPanelStaleness(t *testing.T) {
	t.Parallel()
	interval := 15 * time.Minute
	at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	p := Fresh(1, at)
	if p.Stale(at.Add(freshness.StaleAfterCycles*interval), interval) {
		t.Error("exactly two intervals old must not be stale")
	}
	if !p.Stale(at.Add(freshness.StaleAfterCycles*interval+time.Second), interval) {
		t.Error("older than two intervals must be stale")
	}
	var empty Panel[int]
	if empty.Stale(at.Add(time.Hour*24), interval) {
		t.Error("an empty panel is not stale")
	}
}

func TestSnapshotLastUpdateAndAnyStale(t *testing.T) {
	t.Parallel()
	interval := 15 * time.Minute
	at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	var s Snapshot
	if !s.LastUpdate().IsZero() {
		t.Error("empty snapshot must have no last update")
	}
	s.Weather = Fresh(Weather{}, at)
	s.News = Fresh([]news.Headline{}, at.Add(time.Minute))
	if !s.LastUpdate().Equal(at.Add(time.Minute)) {
		t.Errorf("LastUpdate = %v", s.LastUpdate())
	}
	if s.AnyStale(at.Add(interval), interval) {
		t.Error("fresh snapshot reported stale")
	}
	if !s.AnyStale(at.Add(time.Hour), interval) {
		t.Error("old snapshot not reported stale")
	}
	s.Weather.FetchedAt = at.Add(time.Hour)
	s.News.FetchedAt = at.Add(time.Hour)
	s.Air = Fresh(AirQuality{}, at)
	if !s.AnyStale(at.Add(time.Hour), interval) {
		t.Error("one stale panel must make the snapshot stale")
	}
	s.Air.FetchedAt = at.Add(time.Hour)
	s.Warnings = Fresh([]Warning{}, at)
	if !s.AnyStale(at.Add(time.Hour), interval) {
		t.Error("stale warnings must make the snapshot stale")
	}
}
