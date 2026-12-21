package app

import (
	"errors"
	"image"
	"strings"
	"testing"
	"time"

	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"

	"remarkablepro-common/ui/screens"
)

// openMenu taps the menu button and waits for the menu screen.
func openMenu(t *testing.T, r *rig) {
	t.Helper()
	r.screen.Tap(menuTap)
	if got := r.screen.Wait(t); got.Kind != menuFrame {
		t.Fatalf("menu not shown: %q", got.Kind)
	}
}

func TestMenuClosesTheDashboard(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{}, battery{err: errDown}, snapshots{}, nil)
	r.screen.Wait(t)
	r.screen.Tap(image.Pt(0, 0)) // not the menu button: ignored
	openMenu(t, r)
	r.screen.Tap(image.Pt(0, 0)) // not a menu button: ignored
	r.screen.Tap(centre(geo.Menu[layout.MenuClose]))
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
	if got := r.screen.Wait(t); got.Layout != surface.Portrait {
		t.Fatalf("held portrait, the dashboard was drawn %s", got.Layout)
	}
	last := g.HeadlineBlocks(g.NewsPanel(false), len(hs))
	r.screen.Tap(centre(last[len(last)-1]))
	if got := r.screen.Wait(t); !strings.HasPrefix(got.Kind, "story:h:0:") {
		t.Fatalf("tapping the last portrait headline showed %q", got.Kind)
	}
	r.screen.Wait(t)
	r.screen.Tap(centre(g.StoryBack))
	r.screen.Wait(t)
	r.screen.Tap(image.Pt(g.MenuControl.Min.X+1, g.MenuControl.Min.Y+1))
	if got := r.screen.Wait(t); got.Kind != menuFrame {
		t.Errorf("the portrait corner showed %q, want the menu", got.Kind)
	}
}

func TestMenuBackAndTimeoutLeaveTheScreenAsItWas(t *testing.T) {
	t.Parallel()
	st := &settingsStore{s: validSettings()}
	r := start(t, st, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.Wait(t)
	<-r.waits // the first refresh's wait
	openMenu(t, r)
	r.screen.Tap(centre(geo.Menu[layout.MenuBack]))
	if got := r.screen.Wait(t); got.Kind == menuFrame || got.Layout != geo.Layout {
		t.Errorf("after Back: %q in %s", got.Kind, got.Layout)
	}
	openMenu(t, r)
	if d := <-r.waits; d != screens.MenuTimeout {
		t.Errorf("menu waits %v, want %v", d, screens.MenuTimeout)
	}
	r.ticks <- now // the minute passes with no choice
	if got := r.screen.Wait(t); got.Kind == menuFrame || got.Layout != geo.Layout {
		t.Errorf("after the timeout: %q in %s", got.Kind, got.Layout)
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
	got := r.screen.Wait(t)
	if !strings.HasPrefix(got.Kind, "fault:"+SettingsFault) || !strings.Contains(got.Kind, "headlineCount") {
		t.Errorf("fault frame %q", got.Kind)
	}
	r.screen.Tap(image.Pt(0, 0))
	openMenu(t, r)
	r.screen.Tap(centre(geo.Menu[layout.MenuBack]))
	if got := r.screen.Wait(t); !strings.HasPrefix(got.Kind, "fault:") {
		t.Errorf("after Back on a fault screen: %q", got.Kind)
	}
	openMenu(t, r)
	r.screen.Tap(centre(geo.Menu[layout.MenuClose]))
	<-r.done
}

func TestWindowClosingWhileTheMenuIsOpenEndsTheRun(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.Wait(t)
	openMenu(t, r)
	r.screen.Close()
	<-r.done
}

// sampleInfo is what the tests' About and Licence show.
var sampleInfo = screens.Info{About: screens.About{Title: "Sample App"}, Licence: story.View{Title: "Sample Licence"}}

// FR-033 amendment 5: About shows the app's About until Back; Licence shows
// its licence read like a story; Back on either shows the menu again.
func TestMenuShowsAboutAndLicence(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{}, battery{}, snapshots{}, nil,
		func(d *Deps) { d.Info = sampleInfo })
	r.screen.Wait(t)
	shows := func(want string) {
		t.Helper()
		if got := r.screen.Wait(t); !strings.HasPrefix(got.Kind, want) {
			t.Fatalf("shown %q, want %q", got.Kind, want)
		}
	}
	openMenu(t, r)
	r.screen.Tap(centre(geo.Menu[layout.MenuAbout]))
	shows("about:Sample App")
	r.screen.Tap(centre(geo.AboutBack))
	shows(menuFrame)
	r.screen.Tap(centre(geo.Menu[layout.MenuLicence]))
	shows("licence:Sample Licence:0")
	r.screen.Tap(centre(geo.StoryBack))
	shows(menuFrame)
	r.screen.Tap(centre(geo.Menu[layout.MenuBack]))
	shows("dashboard:")
	openMenu(t, r)
	r.screen.Tap(centre(geo.Menu[layout.MenuAbout]))
	shows("about:Sample App")
	r.screen.Close()
	<-r.done
}

// The fault screen's menu offers About and Licence too.
func TestFaultScreenMenuShowsAboutAndLicence(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil,
		func(d *Deps) { d.Info = sampleInfo })
	r.screen.Wait(t)
	shows := func(want string) {
		t.Helper()
		if got := r.screen.Wait(t); !strings.HasPrefix(got.Kind, want) {
			t.Fatalf("shown %q, want %q", got.Kind, want)
		}
	}
	openMenu(t, r)
	r.screen.Tap(centre(geo.Menu[layout.MenuLicence]))
	shows("licence:Sample Licence:0")
	r.screen.Tap(centre(geo.StoryBack))
	shows(menuFrame)
	r.screen.Tap(centre(geo.Menu[layout.MenuBack]))
	shows("fault:")
	openMenu(t, r)
	r.screen.Tap(centre(geo.Menu[layout.MenuAbout]))
	shows("about:Sample App")
	r.screen.Close()
	<-r.done
}
