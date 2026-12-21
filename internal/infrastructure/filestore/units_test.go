package filestore

import (
	"errors"
	"strings"
	"testing"

	"inkboard/internal/domain"
)

// withUnits is the good settings file with a units key holding word.
func withUnits(word string) string {
	return strings.Replace(goodSettings, "{", `{"units": "`+word+`",`, 1)
}

// TestUnitsAreMetricUnlessTheFileSaysOtherwise holds the units key: missing
// means metric, as every file had before the choice (FR-054); a known word
// is read; any other word is refused naming the field.
func TestUnitsAreMetricUnlessTheFileSaysOtherwise(t *testing.T) {
	t.Parallel()
	if s, err := newStore(writeFile(t, goodSettings)).Load(); err != nil || s.Units != domain.Metric {
		t.Fatalf("no units key: %v, %v", s.Units, err)
	}
	if s, err := newStore(writeFile(t, withUnits("imperial"))).Load(); err != nil || s.Units != domain.Imperial {
		t.Fatalf("imperial: %v, %v", s.Units, err)
	}
	_, err := newStore(writeFile(t, withUnits("kelvin"))).Load()
	if !errors.Is(err, domain.ErrInvalidSetting) || !strings.Contains(err.Error(), "units") {
		t.Errorf("kelvin: %v, want an invalid setting naming units", err)
	}
}

// TestSaveUnitsKeepsOtherKeys holds that saving the units rewrites only them.
func TestSaveUnitsKeepsOtherKeys(t *testing.T) {
	t.Parallel()
	p := writeFile(t, goodSettings)
	store := newStore(p)
	before, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveUnits(domain.Imperial); err != nil {
		t.Fatalf("SaveUnits: %v", err)
	}
	after, err := store.Load()
	if err != nil || after.Units != domain.Imperial || after.PlaceName != before.PlaceName || after.Feed != before.Feed {
		t.Errorf("after saving: %+v, %v", after, err)
	}
}
