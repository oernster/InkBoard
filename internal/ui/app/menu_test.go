package app

import (
	"errors"
	"image"
	"strings"
	"testing"
	"time"

	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"

	"remarkablepro-common/ui/screens"
)

// openMenu taps the menu button and waits for the menu screen.
func openMenu(t *testing.T, r *rig) {
	t.Helper()
	r.screen.taps <- menuTap
	if got := r.screen.wait(t); got.kind != menuFrame {
		t.Fatalf("menu not shown: %q", got.kind)
	}
}

func TestMenuClosesTheDashboard(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{}, battery{err: errDown}, snapshots{}, nil)
	r.screen.wait(t)
	r.screen.taps <- image.Pt(0, 0) // not the menu button: ignored
	openMenu(t, r)
	r.screen.taps <- image.Pt(0, 0) // not a menu button: ignored
	r.screen.taps <- centre(geo.Menu[layout.MenuClose])
	<-r.done
	text := r.log.text()
	if !strings.Contains(text, "closed from the menu") || !strings.Contains(text, "battery: down") {
		t.Errorf("log:\n%s", text)
	}
}

// TestPortraitTapsAreReadAgainstThePortraitGeometry opens the menu from the
// portrait footer's corner and a story from a headline in its right column,
// on a tablet held portrait from the start.
func TestPortraitTapsAreReadAgainstThePortraitGeometry(t *testing.T) {
	t.Parallel()
	g := layout.Portrait
	hs := make([]news.Headline, domain.MaxHeadlines)
	for i := range hs {
		hs[i] = news.Headline{Title: string(rune('a' + i)), Published: now.Add(-time.Duration(i) * time.Minute)}
	}
	snap := snapshots{snap: domain.Snapshot{News: domain.Fresh(hs, now)}}
	st := &settingsStore{s: validSettings()}
	r := start(t, st, fakePainter{}, battery{}, snap, nil, inPortrait, func(d *Deps) { d.Articles = articles{} })
	if got := r.screen.wait(t); got.layout != surface.Portrait {
		t.Fatalf("held portrait, the dashboard was drawn %s", got.layout)
	}
	last := g.HeadlineBlocks(g.NewsPanel(false), len(hs))
	r.screen.taps <- centre(last[len(last)-1])
	if got := r.screen.wait(t); !strings.HasPrefix(got.kind, "story:h:0:") {
		t.Fatalf("tapping the last portrait headline showed %q", got.kind)
	}
	r.screen.wait(t)
	r.screen.taps <- centre(g.StoryBack)
	r.screen.wait(t)
	r.screen.taps <- image.Pt(g.MenuControl.Min.X+1, g.MenuControl.Min.Y+1)
	if got := r.screen.wait(t); got.kind != menuFrame {
		t.Errorf("the portrait corner showed %q, want the menu", got.kind)
	}
}

func TestMenuBackAndTimeoutLeaveTheScreenAsItWas(t *testing.T) {
	t.Parallel()
	st := &settingsStore{s: validSettings()}
	r := start(t, st, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.wait(t)
	<-r.waits // the first refresh's wait
	openMenu(t, r)
	r.screen.taps <- centre(geo.Menu[layout.MenuBack])
	if got := r.screen.wait(t); got.kind == menuFrame || got.layout != geo.Layout {
		t.Errorf("after Back: %q in %s", got.kind, got.layout)
	}
	openMenu(t, r)
	if d := <-r.waits; d != screens.MenuTimeout {
		t.Errorf("menu waits %v, want %v", d, screens.MenuTimeout)
	}
	r.ticks <- now // the minute passes with no choice
	if got := r.screen.wait(t); got.kind == menuFrame || got.layout != geo.Layout {
		t.Errorf("after the timeout: %q in %s", got.kind, got.layout)
	}
	if st.saves != 0 {
		t.Errorf("settings saved %d times with nothing chosen", st.saves)
	}
	openMenu(t, r)
	r.cancel() // cancelled while the menu is open
	<-r.done
}

func TestFaultScreenMenuGoesBackAndCloses(t *testing.T) {
	t.Parallel()
	st := &settingsStore{err: errors.New("headlineCount: 99 is outside 5 to 8")}
	r := start(t, st, fakePainter{}, battery{}, snapshots{}, nil)
	got := r.screen.wait(t)
	if !strings.HasPrefix(got.kind, "fault:"+SettingsFault) || !strings.Contains(got.kind, "headlineCount") {
		t.Errorf("fault frame %q", got.kind)
	}
	r.screen.taps <- image.Pt(0, 0)
	openMenu(t, r)
	r.screen.taps <- centre(geo.Menu[layout.MenuBack])
	if got := r.screen.wait(t); !strings.HasPrefix(got.kind, "fault:") {
		t.Errorf("after Back on a fault screen: %q", got.kind)
	}
	openMenu(t, r)
	r.screen.taps <- centre(geo.Menu[layout.MenuClose])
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
