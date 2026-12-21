package app

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"
)

// FR-043: whatever is showing is drawn again in the other layout when the
// tablet is turned; taps from then on are read against that layout.

// expectIn reads the next frame and checks what it is and its layout.
func expectIn(t *testing.T, r *rig, kind string, l surface.Layout) {
	t.Helper()
	if got := r.screen.wait(t); !strings.HasPrefix(got.kind, kind) || got.layout != l {
		t.Fatalf("frame %q in %s, want %q in %s", got.kind, got.layout, kind, l)
	}
}

func TestATurnRedrawsTheDashboardWithTheLayoutsOwnHeadlines(t *testing.T) {
	t.Parallel()
	hs := make([]news.Headline, domain.MaxHeadlines)
	for i := range hs {
		hs[i] = news.Headline{Title: "h", Published: now.Add(-time.Duration(i) * time.Minute)}
	}
	snap := snapshots{snap: domain.Snapshot{News: domain.Fresh(hs, now)}}
	var drawn int
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{headlines: &drawn}, battery{}, snap, nil)
	expectIn(t, r, "dashboard:", surface.Landscape)
	if drawn != validSettings().HeadlineCount {
		t.Errorf("landscape drew %d headlines, want the owner's %d", drawn, validSettings().HeadlineCount)
	}
	<-r.waits
	r.screen.turn(t, surface.Portrait)
	expectIn(t, r, "dashboard:", surface.Portrait)
	if drawn != domain.MaxHeadlines {
		t.Errorf("portrait drew %d headlines, want %d", drawn, domain.MaxHeadlines)
	}
	p := layout.Portrait
	r.screen.taps <- centre(p.MenuControl)
	expectIn(t, r, menuFrame, surface.Portrait)
}

func TestATurnRedrawsTheMenuAndItsButtonsFollow(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.wait(t)
	openMenu(t, r)
	r.screen.turn(t, surface.Portrait)
	expectIn(t, r, menuFrame, surface.Portrait)
	r.screen.taps <- centre(layout.Portrait.Menu[layout.MenuClose])
	<-r.done
}

func TestATurnLaysTheStoryOutAgainKeepingAPageItStillHas(t *testing.T) {
	t.Parallel()
	r := openStory(t, articles{paragraphs: []string{"a", "b", "c"}})
	r.screen.wait(t)
	<-r.waits
	for range 2 {
		r.screen.taps <- centre(geo.StoryNext)
		r.screen.wait(t)
		<-r.waits
	}
	// Landscape gave three pages; portrait gives two, so the third becomes
	// the last portrait page.
	r.screen.turn(t, surface.Portrait)
	expectIn(t, r.rig, "story:Second:1:", surface.Portrait)
	r.screen.taps <- centre(layout.Portrait.StoryPrev)
	expectIn(t, r.rig, "story:Second:0:", surface.Portrait)
	<-r.waits
	r.screen.taps <- centre(layout.Portrait.StoryBack)
	expectIn(t, r.rig, "dashboard:", surface.Portrait)
}

func TestATurnRedrawsAChoiceScreenAndItsButtonsFollow(t *testing.T) {
	t.Parallel()
	r := openFeeds(t, &settingsStore{s: validSettings()}, snapshots{}, "-1")
	r.screen.turn(t, surface.Portrait)
	expectIn(t, r, categoriesFrame+"-1", surface.Portrait)
	r.screen.taps <- centre(layout.Portrait.ChoiceButtons(len(sampleCatalogue))[1])
	expectIn(t, r, "choices:Sport:-1", surface.Portrait)
}

func TestATurnRedrawsTheFaultScreen(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil, inPortrait)
	expectIn(t, r, "fault:"+SettingsFault, surface.Portrait)
	r.screen.turn(t, surface.Landscape)
	expectIn(t, r, "fault:"+SettingsFault, surface.Landscape)
}
