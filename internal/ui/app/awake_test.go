package app

import (
	"context"
	"testing"

	"inkboard/internal/application"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/testkit"
)

// heldNews and heldArticles note how many holds there are when asked.
type heldNews struct {
	holds *testkit.Holds
	seen  chan int
}

func (h heldNews) Headlines(context.Context, string) ([]news.Headline, error) {
	h.seen <- h.holds.Held()
	return nil, errDown
}

type heldArticles heldNews

func (h heldArticles) Article(context.Context, string) ([]story.Part, error) {
	h.seen <- h.holds.Held()
	return []story.Part{{Text: "The full text."}}, nil
}

// FR-022: the tablet is held awake while a refresh or a story is fetched,
// since a sleeping one fetches nothing; it is let go afterwards.
func TestTheTabletIsHeldAwakeWhileFetching(t *testing.T) {
	t.Parallel()
	holds, seen := &testkit.Holds{}, make(chan int, 1)
	snap, stories := withStories(articles{}, nil)
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{}, battery{}, snap, nil, stories, func(d *Deps) {
		d.Awake = holds.Hold
		d.Articles = heldArticles{holds, seen}
		d.Refresher = application.NewRefresher(application.Sources{Weather: weather{}, Air: air{}, Warnings: warnings{}, News: heldNews{holds, seen}}, snap, clock{}, d.Log)
	})
	r.screen.Wait(t)
	<-r.waits
	r.ticks <- now
	if held := <-seen; held != 1 {
		t.Errorf("%d holds during a refresh", held)
	}
	r.screen.Wait(t)
	if held := holds.Held(); held != 0 {
		t.Errorf("%d holds after the refresh", held)
	}
	r.screen.Tap(headlineTap(1, 2))
	if held := <-seen; held != 1 {
		t.Errorf("%d holds while a story is fetched", held)
	}
	r.screen.Wait(t) // the summary, then the full text
	r.screen.Wait(t)
	if held := holds.Held(); held != 0 {
		t.Errorf("%d holds after the story", held)
	}
}
