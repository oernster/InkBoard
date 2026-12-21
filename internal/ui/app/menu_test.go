package app

import (
	"errors"
	"image"
	"strings"
	"testing"

	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
)

// openMenu taps the menu button and waits for the menu screen.
func openMenu(t *testing.T, r *rig) {
	t.Helper()
	r.screen.taps <- menuTap
	if got := r.screen.wait(t); got.kind != menuFrame {
		t.Fatalf("menu not shown: %q", got.kind)
	}
}

func TestMenuTurnsTheScreenAndSaves(t *testing.T) {
	t.Parallel()
	st := &settingsStore{s: validSettings(), saveErr: errDown}
	r := start(t, st, fakePainter{}, battery{err: errDown}, snapshots{}, nil)
	r.screen.wait(t)
	r.screen.taps <- image.Pt(0, 0) // not the menu button: ignored
	openMenu(t, r)
	r.screen.taps <- image.Pt(0, 0) // not a menu button: ignored
	r.screen.taps <- centre(layout.MenuTurn)
	got := r.screen.wait(t)
	if !strings.HasPrefix(got.kind, "dashboard:") || got.rotation != domain.RotationHalf || st.saved != domain.RotationHalf {
		t.Errorf("after turning: %q shown at %d, saved %d", got.kind, got.rotation, st.saved)
	}
	r.cancel()
	<-r.done
	text := r.log.text()
	if !strings.Contains(text, "saving rotation: down") || !strings.Contains(text, "battery: down") {
		t.Errorf("log:\n%s", text)
	}
}

func TestMenuClosesTheDashboard(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.wait(t)
	openMenu(t, r)
	r.screen.taps <- centre(layout.MenuClose)
	<-r.done
	if !strings.Contains(r.log.text(), "closed from the menu") {
		t.Errorf("log:\n%s", r.log.text())
	}
}

func TestMenuBackAndTimeoutLeaveTheScreenAsItWas(t *testing.T) {
	t.Parallel()
	st := &settingsStore{s: validSettings()}
	r := start(t, st, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.wait(t)
	<-r.waits // the first refresh's wait
	openMenu(t, r)
	r.screen.taps <- centre(layout.MenuBack)
	if got := r.screen.wait(t); got.kind == menuFrame || got.rotation != domain.RotationUpright {
		t.Errorf("after Back: %q at %d", got.kind, got.rotation)
	}
	openMenu(t, r)
	if d := <-r.waits; d != MenuTimeout {
		t.Errorf("menu waits %v, want %v", d, MenuTimeout)
	}
	r.ticks <- now // the minute passes with no choice
	if got := r.screen.wait(t); got.kind == menuFrame || got.rotation != domain.RotationUpright {
		t.Errorf("after the timeout: %q at %d", got.kind, got.rotation)
	}
	if st.saves != 0 {
		t.Errorf("rotation saved %d times without a turn", st.saves)
	}
	openMenu(t, r)
	r.cancel() // cancelled while the menu is open
	<-r.done
}

func TestFaultScreenMenuTurnsAndCloses(t *testing.T) {
	t.Parallel()
	st := &settingsStore{err: errors.New("headlineCount: 99 is outside 5 to 8")}
	r := start(t, st, fakePainter{}, battery{}, snapshots{}, nil)
	got := r.screen.wait(t)
	if !strings.HasPrefix(got.kind, "fault:"+SettingsFault) || !strings.Contains(got.kind, "headlineCount") {
		t.Errorf("fault frame %q", got.kind)
	}
	r.screen.taps <- image.Pt(0, 0)
	openMenu(t, r)
	r.screen.taps <- centre(layout.MenuTurn)
	if got := r.screen.wait(t); !strings.HasPrefix(got.kind, "fault:") || got.rotation != domain.RotationHalf {
		t.Errorf("fault after turning: %q at %d", got.kind, got.rotation)
	}
	openMenu(t, r)
	r.screen.taps <- centre(layout.MenuClose)
	<-r.done
}

func TestWindowClosingWhileTheMenuIsOpenEndsTheRun(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.wait(t)
	openMenu(t, r)
	close(r.screen.closed)
	<-r.done
}
