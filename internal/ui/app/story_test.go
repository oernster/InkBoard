package app

import (
	"context"
	"image"
	"strings"
	"testing"
	"time"

	"inkboard/internal/application"
	"inkboard/internal/domain"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"

	"remarkablepro-common/ui/screens"
)

// articles answers every link with the same paragraphs or error.
type articles struct {
	paragraphs []string
	err        error
}

func (f articles) Article(context.Context, string) ([]story.Part, error) {
	var parts []story.Part
	for _, p := range f.paragraphs {
		parts = append(parts, story.Part{Text: p})
	}
	return parts, f.err
}

// storyRig is a rig with a story open; timeouts fires the story's timeout
// alone, since every other wait shares the rig's ticks.
type storyRig struct {
	*rig
	timeouts chan time.Time
}

// withStories caches two headlines, serves every story from src and gives the
// story timeout its own channel.
func withStories(src articles, timeouts chan time.Time) (snapshots, func(*Deps)) {
	hs := []news.Headline{
		{Title: "First", Description: "One.", Published: now, Link: "https://example.com/1"},
		{Title: "Second", Description: "Two.", Published: now, Link: "https://example.com/2"},
	}
	snap := snapshots{snap: domain.Snapshot{News: domain.Fresh(hs, now)}}
	return snap, func(d *Deps) {
		d.Articles = src
		after := d.After
		d.After = func(wait time.Duration) <-chan time.Time {
			ticks := after(wait)
			if wait == screens.StoryTimeout {
				return timeouts
			}
			return ticks
		}
	}
}

// headlineTap taps headline i of n on a dashboard with no warning, just
// inside its block's top-left corner: a tap read without the panels' scale
// lands outside the block there (FR-048).
func headlineTap(i, n int) image.Point {
	return geo.OnScreen(geo.HeadlineBlocks(geo.NewsPanel(false), n)[i].Min.Add(image.Pt(1, 1)))
}

// openStory starts the app and taps the second of the two headlines,
// answering the first refresh wait so the dashboard is idle.
func openStory(t *testing.T, src articles) storyRig {
	t.Helper()
	timeouts := make(chan time.Time)
	snap, opt := withStories(src, timeouts)
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{}, battery{}, snap, nil, opt)
	r.screen.Wait(t)
	<-r.waits
	r.screen.Tap(headlineTap(1, 2))
	if got := r.screen.Wait(t); got.Kind != "story:Second:0:"+story.Fetching {
		t.Fatalf("waiting frame %q", got.Kind)
	}
	return storyRig{rig: r, timeouts: timeouts}
}

func TestTappingAHeadlineOpensItsStoryAndPagesThrough(t *testing.T) {
	t.Parallel()
	r := openStory(t, articles{paragraphs: []string{"a", "b", "c"}})
	if got := r.screen.Wait(t); got.Kind != "story:Second:0:" {
		t.Fatalf("story frame %q", got.Kind)
	}
	if d := <-r.waits; d != screens.StoryTimeout {
		t.Fatalf("story waits %v", d)
	}
	// Previous on the first page does nothing; Next twice reaches the last
	// page; Next there does nothing; Previous goes back one.
	for _, step := range []struct {
		tap  image.Point
		want string
	}{
		{centre(geo.StoryPrev), ""},
		{centre(geo.StoryNext), "story:Second:1:"},
		{centre(geo.StoryNext), "story:Second:2:"},
		{centre(geo.StoryNext), ""},
		{centre(geo.StoryPrev), "story:Second:1:"},
	} {
		r.screen.Tap(step.tap)
		if step.want == "" {
			continue
		}
		if got := r.screen.Wait(t); got.Kind != step.want {
			t.Fatalf("after a tap: frame %q, want %q", got.Kind, step.want)
		}
		<-r.waits
	}
	r.screen.Tap(centre(geo.StoryBack))
	if got := r.screen.Wait(t); !strings.HasPrefix(got.Kind, "dashboard:") {
		t.Fatalf("Back showed %q", got.Kind)
	}
}

func TestAStoryThatCannotBeFetchedShowsTheSummaryAndIsLogged(t *testing.T) {
	t.Parallel()
	r := openStory(t, articles{err: errDown})
	if got := r.screen.Wait(t); !strings.Contains(got.Kind, story.NoFullText) {
		t.Fatalf("frame %q", got.Kind)
	}
	<-r.waits
	r.cancel()
	<-r.done
	if !strings.Contains(r.log.text(), "story https://example.com/2: down") {
		t.Fatalf("log:\n%s", r.log.text())
	}
}

func TestAStoryLeftAloneReturnsToTheDashboardAndRefreshesRunMeanwhile(t *testing.T) {
	t.Parallel()
	r := openStory(t, articles{paragraphs: []string{"a"}})
	r.screen.Wait(t)
	<-r.waits
	// A refresh falls due while the story is open: it runs and sets the next
	// wait without leaving the story. Then the story times out.
	r.ticks <- now
	if d := <-r.waits; d != validSettings().RefreshInterval {
		t.Fatalf("refresh during the story set a wait of %v", d)
	}
	r.timeouts <- now
	if got := r.screen.Wait(t); got.Kind != "dashboard:Updated 09:00" {
		t.Fatalf("after the timeout: %q", got.Kind)
	}
}

func TestAStoryEndsWithTheWindowAndTheRun(t *testing.T) {
	t.Parallel()
	r := openStory(t, articles{paragraphs: []string{"a"}})
	r.screen.Wait(t)
	r.screen.Close()
	<-r.done
	r2 := openStory(t, articles{paragraphs: []string{"a"}})
	r2.screen.Wait(t)
	r2.cancel()
	<-r2.done
}

func TestTapsBesideTheHeadlinesOpenNothing(t *testing.T) {
	t.Parallel()
	if _, ok := headlineAt(geo, application.DashboardView{}, headlineTap(0, 2)); ok {
		t.Error("a dashboard with no news opened a story")
	}
	v := application.DashboardView{News: application.NewsView{HasData: true, Headlines: []news.Headline{{Title: "x"}}}}
	if _, ok := headlineAt(geo, v, image.Pt(0, 0)); ok {
		t.Error("a tap outside the panel opened a story")
	}
	if h, ok := headlineAt(geo, v, headlineTap(0, 1)); !ok || h.Title != "x" {
		t.Errorf("a tap on the headline gave %+v, %v", h, ok)
	}
}
