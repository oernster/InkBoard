package domain

import (
	"math"
	"testing"
)

// TestUnitsReadAndWriteTheirSettingsWord holds the settings file's words for
// each system, in the order the choice screen lists them.
func TestUnitsReadAndWriteTheirSettingsWord(t *testing.T) {
	t.Parallel()
	want := map[Units]string{Metric: "metric", Imperial: "imperial"}
	all := AllUnits()
	if len(all) != len(want) || all[0] != Metric || all[1] != Imperial {
		t.Fatalf("AllUnits = %v, want metric then imperial", all)
	}
	for u, word := range want {
		if u.String() != word {
			t.Errorf("%d.String() = %q, want %q", u, u.String(), word)
		}
		if got, ok := ParseUnits(word); !ok || got != u {
			t.Errorf("ParseUnits(%q) = %v, %v", word, got, ok)
		}
	}
	if got, ok := ParseUnits("kelvin"); ok || got != Metric {
		t.Errorf("ParseUnits(kelvin) = %v, %v; want metric, false", got, ok)
	}
}

// TestWithUnitsChangesOnlyTheUnits holds the copy method: the copy shows
// another system and the original is untouched.
func TestWithUnitsChangesOnlyTheUnits(t *testing.T) {
	t.Parallel()
	s := Settings{PlaceName: "Sample Town"}
	got := s.WithUnits(Imperial)
	if got.Units != Imperial || got.PlaceName != s.PlaceName || s.Units != Metric {
		t.Errorf("WithUnits: got %+v from %+v", got, s)
	}
}

// TestConversionsMatchKnownPoints holds each conversion against values that
// are known by definition or by the standard atmosphere.
func TestConversionsMatchKnownPoints(t *testing.T) {
	t.Parallel()
	const near = 0.01
	for _, c := range []struct {
		name      string
		got, want float64
	}{
		{"freezing", Fahrenheit(0), 32},
		{"boiling", Fahrenheit(100), 212},
		{"minus forty", Fahrenheit(-40), -40},
		{"one mile an hour", MilesPerHour(1.609344), 1},
		{"standard atmosphere", InchesOfMercury(1013.25), 29.92},
	} {
		if math.Abs(c.got-c.want) > near {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
}
