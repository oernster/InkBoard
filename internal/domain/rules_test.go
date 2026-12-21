package domain

import (
	"math"
	"strings"
	"testing"
	"time"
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

func TestBatteryLowAtOrBelowThreshold(t *testing.T) {
	t.Parallel()
	if !(Battery{Percent: 20}).Low(20) || (Battery{Percent: 21}).Low(20) {
		t.Error("low threshold must include the threshold itself")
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

func TestNewestFirstSortsAndLimitsWithoutChangingInput(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	in := []Headline{{Title: "old", Published: base}, {Title: "new", Published: base.Add(time.Hour)}, {Title: "mid", Published: base.Add(time.Minute)}}
	got := NewestFirst(in, 2)
	if len(got) != 2 || got[0].Title != "new" || got[1].Title != "mid" {
		t.Errorf("got %+v", got)
	}
	if in[0].Title != "old" {
		t.Error("input was reordered")
	}
	if len(NewestFirst(in, 5)) != 3 {
		t.Error("limit above length must keep everything")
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

func TestFitWordsCutsAtAWordBoundary(t *testing.T) {
	t.Parallel()
	maxLen := func(n int) func(string) bool {
		return func(s string) bool { return len([]rune(s)) <= n }
	}
	cases := []struct {
		text string
		max  int
		want string
	}{
		{"short", 10, "short"},
		{"one two three four", 10, "one two…"},
		{"one two three four", 4, "one…"},
		{"unbreakable", 4, "…"},
	}
	for _, c := range cases {
		if got := FitWords(c.text, maxLen(c.max)); got != c.want {
			t.Errorf("FitWords(%q, %d) = %q, want %q", c.text, c.max, got, c.want)
		}
	}
}

func TestWrapWordsFillsLinesThenEllipsises(t *testing.T) {
	t.Parallel()
	fits := func(s string) bool { return len([]rune(s)) <= 9 }
	cases := []struct {
		text  string
		lines int
		want  string
	}{
		{"", 2, ""},
		{"one two", 2, "one two"},
		{"one two three four five", 2, "one two|three…"},
		{"one two three", 3, "one two|three"},
		{"enormousword next", 2, "enormousword|next"},
		{"one two three", 1, "one two…"},
	}
	for _, c := range cases {
		if got := strings.Join(WrapWords(c.text, fits, c.lines), "|"); got != c.want {
			t.Errorf("WrapWords(%q, %d) = %q, want %q", c.text, c.lines, got, c.want)
		}
	}
}

func TestPanelStaleness(t *testing.T) {
	t.Parallel()
	interval := 15 * time.Minute
	at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	p := Fresh(1, at)
	if p.Stale(at.Add(StaleAfterCycles*interval), interval) {
		t.Error("exactly two intervals old must not be stale")
	}
	if !p.Stale(at.Add(StaleAfterCycles*interval+time.Second), interval) {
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
	s.News = Fresh([]Headline{}, at.Add(time.Minute))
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
