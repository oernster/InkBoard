package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"inkboard/internal/domain"

	"remarkablepro-common/domain/news"
)

var refreshAt = time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)

func testSettings() domain.Settings {
	return domain.Settings{
		Latitude: 51.5, Longitude: -0.1, PlaceName: "Sample Town", Zone: time.UTC,
		WarningRegion: "se", HeadlineCount: 2, RefreshInterval: 15 * time.Minute,
		LowBatteryPercent: 20,
		Feed:              news.Feed{Name: "Sample News", URL: "https://example.com/news.xml"},
	}
}

// otherFeed is a feed to choose in place of testSettings' own.
var otherFeed = news.Feed{Name: "Other News", URL: "https://example.org/rss"}

func TestChooseFeedSavesItAndDropsTheOldHeadlines(t *testing.T) {
	t.Parallel()
	snap := domain.Snapshot{News: domain.Fresh([]news.Headline{{Title: "old"}}, refreshAt)}
	store := &fakeSettingsStore{}
	s, got, err := ChooseFeed(store, testSettings(), snap, otherFeed)
	if err != nil || s.Feed != otherFeed || store.feed != otherFeed {
		t.Fatalf("chose %+v, saved %+v, err %v", s.Feed, store.feed, err)
	}
	if got.News.HasData || !snap.News.HasData {
		t.Fatal("the old headlines were kept; else the caller's snapshot was changed")
	}
	store.err = errors.New("disk full")
	s, _, err = ChooseFeed(store, testSettings(), snap, otherFeed)
	if s.Feed != otherFeed || !errors.Is(err, store.err) {
		t.Fatalf("a failed save gave %+v, %v", s.Feed, err)
	}
}

func TestRefreshStoresEverySuccess(t *testing.T) {
	t.Parallel()
	warnings := &fakeWarnings{ws: []domain.Warning{{Level: domain.WarningYellow, Title: "ice"}}, mu: &sync.Mutex{}}
	news := fakeNews{hs: []news.Headline{
		{Title: "a", Published: refreshAt}, {Title: "b", Published: refreshAt.Add(time.Hour)}, {Title: "c", Published: refreshAt.Add(time.Minute)},
	}}
	store := &fakeStore{}
	log := &recordingLog{}
	r := NewRefresher(Sources{
		Weather: fakeWeather{w: domain.Weather{Current: domain.Current{TemperatureC: 7}}},
		Air:     fakeAir{a: domain.AirQuality{EAQI: 12}}, Warnings: warnings, News: news,
	}, store, fixedClock{refreshAt}, log)

	got := r.Refresh(context.Background(), testSettings(), domain.Snapshot{})

	if !got.Weather.HasData || got.Weather.Value.Current.TemperatureC != 7 || !got.Weather.FetchedAt.Equal(refreshAt) {
		t.Errorf("weather panel %+v", got.Weather)
	}
	if !got.Air.HasData || got.Air.Value.EAQI != 12 {
		t.Errorf("air panel %+v", got.Air)
	}
	if len(got.Warnings.Value) != 1 || warnings.region != "se" {
		t.Errorf("warnings %+v region %q", got.Warnings, warnings.region)
	}
	if len(got.News.Value) != 3 || got.News.Value[0].Title != "b" || got.News.Value[1].Title != "c" || got.News.Value[2].Title != "a" {
		t.Errorf("news must be newest first: %+v", got.News.Value)
	}
	if len(store.saved) != 1 {
		t.Errorf("saved %d snapshots, want 1", len(store.saved))
	}
	if log.count() != 0 {
		t.Errorf("unexpected log lines %v", log.lines)
	}
}

func TestRefreshKeepsPreviousPanelWhenASourceFails(t *testing.T) {
	t.Parallel()
	earlier := refreshAt.Add(-time.Hour)
	prev := domain.Snapshot{
		Weather:  domain.Fresh(domain.Weather{Current: domain.Current{TemperatureC: 3}}, earlier),
		Air:      domain.Fresh(domain.AirQuality{EAQI: 50}, earlier),
		Warnings: domain.Fresh([]domain.Warning{}, earlier),
		News:     domain.Fresh([]news.Headline{{Title: "old"}}, earlier),
	}
	log := &recordingLog{}
	r := NewRefresher(Sources{
		Weather:  fakeWeather{err: errSource},
		Air:      fakeAir{err: errSource},
		Warnings: &fakeWarnings{err: errSource, mu: &sync.Mutex{}},
		News:     fakeNews{err: errSource},
	}, &fakeStore{}, fixedClock{refreshAt}, log)

	got := r.Refresh(context.Background(), testSettings(), prev)

	if got.Weather.Value.Current.TemperatureC != 3 || !got.Weather.FetchedAt.Equal(earlier) {
		t.Errorf("weather was not kept with its old time: %+v", got.Weather)
	}
	if got.Air.Value.EAQI != 50 || got.News.Value[0].Title != "old" || !got.Warnings.FetchedAt.Equal(earlier) {
		t.Errorf("panels not kept: %+v", got)
	}
	if log.count() != 4 {
		t.Errorf("want one log line per failed source, got %v", log.lines)
	}
}

func TestRefreshSurvivesAPanickingSourceAndASaveFailure(t *testing.T) {
	t.Parallel()
	log := &recordingLog{}
	r := NewRefresher(Sources{
		Weather: fakeWeather{panic: true}, Air: fakeAir{}, News: fakeNews{},
		Warnings: &fakeWarnings{mu: &sync.Mutex{}},
	}, &fakeStore{saveErr: errors.New("disk full")}, fixedClock{refreshAt}, log)

	got := r.Refresh(context.Background(), testSettings(), domain.Snapshot{})

	if got.Weather.HasData || !got.Air.HasData {
		t.Errorf("panic must leave only the weather panel empty: %+v", got)
	}
	joined := strings.Join(log.lines, "\n")
	if !strings.Contains(joined, "weather panicked") || !strings.Contains(joined, "disk full") {
		t.Errorf("log does not report both failures:\n%s", joined)
	}
}

func TestRefreshKeepsTheMostAnyLayoutShows(t *testing.T) {
	t.Parallel()
	var hs []news.Headline
	for i := range domain.MaxHeadlines + 2 {
		hs = append(hs, news.Headline{Title: fmt.Sprintf("h%d", i), Published: refreshAt.Add(time.Duration(i) * time.Minute)})
	}
	r := NewRefresher(Sources{
		Weather: fakeWeather{}, Air: fakeAir{}, News: fakeNews{hs: hs},
		Warnings: &fakeWarnings{mu: &sync.Mutex{}},
	}, &fakeStore{}, fixedClock{refreshAt}, &recordingLog{})
	got := r.Refresh(context.Background(), testSettings(), domain.Snapshot{})
	if len(got.News.Value) != domain.MaxHeadlines {
		t.Errorf("kept %d headlines, want %d", len(got.News.Value), domain.MaxHeadlines)
	}
}

// FR-018 amendment 1: a feed giving one story under two links and two titles
// has it shown once; the panel is still full.
func TestAStoryToldTwiceLeavesThePanelFull(t *testing.T) {
	t.Parallel()
	hs := []news.Headline{
		{Title: "storm: villages cut off", Description: "Eleven villages cut off", Link: "https://example.com/new", Published: refreshAt.Add(time.Hour)},
		{Title: "storm: roads shut", Description: "Eleven villages cut off", Link: "https://example.com/old", Published: refreshAt.Add(time.Minute)},
	}
	for i := range domain.MaxHeadlines {
		hs = append(hs, news.Headline{Title: fmt.Sprintf("h%d", i), Published: refreshAt.Add(-time.Duration(i) * time.Minute)})
	}
	r := NewRefresher(Sources{
		Weather: fakeWeather{}, Air: fakeAir{}, News: fakeNews{hs: hs},
		Warnings: &fakeWarnings{mu: &sync.Mutex{}},
	}, &fakeStore{}, fixedClock{refreshAt}, &recordingLog{})
	got := r.Refresh(context.Background(), testSettings(), domain.Snapshot{}).News.Value
	if len(got) != domain.MaxHeadlines || got[0].Title != "storm: villages cut off" || got[1].Title != "h0" {
		t.Errorf("kept %+v", got)
	}
}
