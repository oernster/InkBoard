package app

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/domain/news"

	"remarkablepro-display/internal/ui/layout"
)

var (
	sciOne          = news.Feed{Name: "Science One", URL: "https://example.com/s1"}
	sciTwo          = news.Feed{Name: "Science Two", URL: "https://example.com/s2"}
	sampleCatalogue = []news.Category{
		{Name: "Science", Feeds: []news.Feed{sciOne, sciTwo}},
		{Name: "Sport", Feeds: []news.Feed{{Name: "Sport One", URL: "https://example.com/p1"}}},
	}
	categoriesFrame = "choices:" + catalogue.Title + ":"
)

func withCatalogue(d *Deps) { d.Catalogue = sampleCatalogue }

// openFeeds opens the menu, then the categories, on a running dashboard whose
// first refresh wait has been read; it checks the category marked.
func openFeeds(t *testing.T, st *settingsStore, snap snapshots, marked string) *rig {
	t.Helper()
	r := start(t, st, fakePainter{}, battery{}, snap, nil, withCatalogue)
	r.screen.wait(t)
	<-r.waits
	openMenu(t, r)
	<-r.waits // the menu's timeout
	r.screen.taps <- centre(geo.Menu[layout.MenuFeeds])
	expectChoices(t, r, categoriesFrame+marked)
	return r
}

// expectChoices reads the next frame, checks it, then reads its timeout.
func expectChoices(t *testing.T, r *rig, want string) {
	t.Helper()
	if got := r.screen.wait(t); got.kind != want {
		t.Fatalf("frame %q, want %q", got.kind, want)
	}
	<-r.waits
}

// tapChoice taps choice i of a screen holding n.
func tapChoice(r *rig, i, n int) { r.screen.taps <- centre(geo.ChoiceButtons(n)[i]) }

func TestChoosingAFeedByCategorySavesItAndRefreshesAtOnce(t *testing.T) {
	t.Parallel()
	st := &settingsStore{s: validSettings(), saveErr: errDown}
	old := snapshots{snap: domain.Snapshot{News: domain.Fresh([]news.Headline{{Title: "old"}}, now)}}
	r := openFeeds(t, st, old, "-1")
	r.screen.taps <- image.Pt(0, 0) // not a button: ignored
	tapChoice(r, 0, len(sampleCatalogue))
	expectChoices(t, r, "choices:Science:-1")
	tapChoice(r, 1, len(sampleCatalogue[0].Feeds))
	r.screen.wait(t)
	if d := <-r.waits; d != 0 {
		t.Fatalf("after choosing, the next refresh waits %v, want at once", d)
	}
	if st.feed != sciTwo {
		t.Fatalf("saved %+v", st.feed)
	}
	r.cancel()
	<-r.done
	text := r.log.text()
	if !strings.Contains(text, `news feed now "Science Two"`) || !strings.Contains(text, "saving the feed: down") {
		t.Fatalf("log:\n%s", text)
	}
}

func TestTheOwnersFeedsComeFirstWithTheOneInUseMarked(t *testing.T) {
	t.Parallel()
	s := validSettings()
	s.Feed = sciTwo
	s.Feeds = []news.Feed{sciOne, sciTwo}
	r := openFeeds(t, &settingsStore{s: s}, snapshots{}, "0")
	tapChoice(r, 0, len(sampleCatalogue)+1)
	expectChoices(t, r, "choices:"+catalogue.OwnFeeds+":1")
	r.cancel()
	<-r.done
}

func TestBackStepsOutOneScreenAtATime(t *testing.T) {
	t.Parallel()
	st := &settingsStore{s: validSettings()}
	r := openFeeds(t, st, snapshots{}, "-1")
	tapChoice(r, 1, len(sampleCatalogue))
	expectChoices(t, r, "choices:Sport:-1")
	tapChoice(r, 1, 1) // Back on the feeds
	expectChoices(t, r, categoriesFrame+"-1")
	tapChoice(r, len(sampleCatalogue), len(sampleCatalogue)) // Back on the categories
	if got := r.screen.wait(t); got.kind != "dashboard:"+application.NotUpdated || st.saves != 0 {
		t.Fatalf("%q shown, %d saves", got.kind, st.saves)
	}
	r.cancel()
	<-r.done
}

func TestAMinuteWithoutAChoiceReturnsToTheDashboard(t *testing.T) {
	t.Parallel()
	for name, onFeeds := range map[string]bool{"categories": false, "feeds": true} {
		st := &settingsStore{s: validSettings()}
		r := openFeeds(t, st, snapshots{}, "-1")
		if onFeeds {
			tapChoice(r, 0, len(sampleCatalogue))
			expectChoices(t, r, "choices:Science:-1")
		}
		r.ticks <- now
		if got := r.screen.wait(t); got.kind != "dashboard:"+application.NotUpdated || st.saves != 0 {
			t.Errorf("%s: %q shown, %d saves", name, got.kind, st.saves)
		}
		r.cancel()
		<-r.done
	}
}

func TestTheChoiceScreensEndWithTheWindowAndTheRun(t *testing.T) {
	t.Parallel()
	r := openFeeds(t, &settingsStore{s: validSettings()}, snapshots{}, "-1")
	close(r.screen.closed)
	<-r.done
	r2 := openFeeds(t, &settingsStore{s: validSettings()}, snapshots{}, "-1")
	tapChoice(r2, 0, len(sampleCatalogue))
	expectChoices(t, r2, "choices:Science:-1")
	r2.cancel()
	<-r2.done
}

func TestChangeNewsFeedOnAFaultScreenReturnsToIt(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil)
	fault := r.screen.wait(t)
	openMenu(t, r)
	r.screen.taps <- centre(geo.Menu[layout.MenuFeeds])
	if got := r.screen.wait(t); got.kind != fault.kind {
		t.Fatalf("after Change news feed: %q", got.kind)
	}
}
