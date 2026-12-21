package application

import (
	"errors"
	"slices"
	"testing"

	"inkboard/internal/domain"

	"remarkablepro-common/domain/surface"
)

// TestImperialConvertsEveryReading holds what the imperial system shows for
// the sample weather: 7.4 C is 45 F, 18.2 km/h is 11 mph, 1012.4 hPa is
// 29.90 inHg; the outlook and its axis are in Fahrenheit too (FR-054).
func TestImperialConvertsEveryReading(t *testing.T) {
	t.Parallel()
	s := viewSettings().WithUnits(domain.Imperial)
	w := ComposeView(s, surface.Landscape, fullSnapshot(viewNow), domain.Battery{}, nil, viewNow).Weather
	for name, c := range map[string][2]string{
		"temp":     {w.Temperature, "45"},
		"unit":     {w.TemperatureUnit, "°F"},
		"legend":   {w.TemperatureLegend, "line: temperature (°F)"},
		"max":      {w.Max, "48°"},
		"wind":     {w.Wind, "11"},
		"windUnit": {w.WindUnit, "mph"},
		"pressure": {w.Pressure, "29.90 inHg"},
		"dayMax":   {w.Days[0].Max, "50°F"},
		"dayMin":   {w.Days[0].Min, "31°F"},
	} {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", name, c[0], c[1])
		}
	}
	if w.Hours[0].Temperature != domain.Fahrenheit(2) {
		t.Errorf("first outlook hour %v, want %v", w.Hours[0].Temperature, domain.Fahrenheit(2))
	}
	if w.Axis[0].Label != AxisLabel(w.Axis[0].Value, domain.Imperial) || w.Axis[0].Label[len(w.Axis[0].Label)-1] != 'F' {
		t.Errorf("axis %+v", w.Axis)
	}
}

// TestUnitsChoicesNameWhatEachShows holds the choice screen's labels, in the
// order of the systems.
func TestUnitsChoicesNameWhatEachShows(t *testing.T) {
	t.Parallel()
	want := []string{"Metric: °C, km/h, hPa", "Imperial: °F, mph, inHg"}
	if got := UnitsChoices(); !slices.Equal(got, want) {
		t.Errorf("UnitsChoices = %q, want %q", got, want)
	}
}

// TestChooseUnitsRecordsTheChoice holds that a chosen system is saved and
// put in use; a failed save still applies it for this run.
func TestChooseUnitsRecordsTheChoice(t *testing.T) {
	t.Parallel()
	store := &fakeSettingsStore{}
	got, err := ChooseUnits(store, viewSettings(), domain.Imperial)
	if err != nil || got.Units != domain.Imperial || store.units != domain.Imperial {
		t.Fatalf("got %v, %v; saved %v", got.Units, err, store.units)
	}
	failing := &fakeSettingsStore{err: errors.New("read-only")}
	got, err = ChooseUnits(failing, viewSettings(), domain.Imperial)
	if err == nil || got.Units != domain.Imperial {
		t.Errorf("failed save: got %v, %v; want imperial and an error", got.Units, err)
	}
}
