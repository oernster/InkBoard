package app

import (
	"fmt"
	"strings"
	"testing"

	"inkboard/internal/application"
	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"
)

// unitsFrame is the units choice with the system in use marked.
func unitsFrame(marked domain.Units) string {
	return fmt.Sprintf("choices:%s:%d", application.UnitsTitle, marked)
}

// openUnits opens the menu, then the units choice, on a running dashboard
// whose first refresh wait has been read; it checks the system marked.
func openUnits(t *testing.T, st *settingsStore) *rig {
	t.Helper()
	r := start(t, st, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.Wait(t)
	<-r.waits
	openMenu(t, r)
	<-r.waits // the menu's timeout
	r.screen.Tap(centre(geo.Menu[layout.MenuUnits]))
	expectChoices(t, r, unitsFrame(st.s.Units))
	return r
}

func TestChoosingUnitsSavesThemAndRedraws(t *testing.T) {
	t.Parallel()
	st := &settingsStore{s: validSettings(), saveErr: errDown}
	r := openUnits(t, st)
	tapChoice(r, int(domain.Imperial), len(domain.AllUnits()))
	if got := r.screen.Wait(t); !strings.HasPrefix(got.Kind, "dashboard:") {
		t.Fatalf("after choosing, %q shown", got.Kind)
	}
	if st.units != domain.Imperial || st.saves != 1 {
		t.Fatalf("saved %v in %d saves", st.units, st.saves)
	}
	r.cancel()
	<-r.done
	text := r.log.text()
	if !strings.Contains(text, "units now imperial") || !strings.Contains(text, "saving the units: down") {
		t.Fatalf("log:\n%s", text)
	}
}

func TestBackFromUnitsKeepsThem(t *testing.T) {
	t.Parallel()
	s := validSettings().WithUnits(domain.Imperial)
	st := &settingsStore{s: s}
	r := openUnits(t, st)
	n := len(domain.AllUnits())
	tapChoice(r, n, n) // Back
	if got := r.screen.Wait(t); !strings.HasPrefix(got.Kind, "dashboard:") || st.saves != 0 {
		t.Fatalf("%q shown, %d saves", got.Kind, st.saves)
	}
	r.cancel()
	<-r.done
}

func TestTheUnitsChoiceEndsWithTheWindow(t *testing.T) {
	t.Parallel()
	r := openUnits(t, &settingsStore{s: validSettings()})
	r.screen.Close()
	<-r.done
}

func TestChangeUnitsOnAFaultScreenReturnsToIt(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil)
	fault := r.screen.Wait(t)
	openMenu(t, r)
	r.screen.Tap(centre(geo.Menu[layout.MenuUnits]))
	if got := r.screen.Wait(t); got.Kind != fault.Kind {
		t.Fatalf("after Change units: %q", got.Kind)
	}
}
