package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"remarkablepro-display/internal/domain"
)

var errSource = errors.New("source down")

type fakeWeather struct {
	w     domain.Weather
	err   error
	panic bool
}

func (f fakeWeather) Weather(context.Context, domain.Settings) (domain.Weather, error) {
	if f.panic {
		panic("weather adapter bug")
	}
	return f.w, f.err
}

type fakeAir struct {
	a   domain.AirQuality
	err error
}

func (f fakeAir) Air(context.Context, domain.Settings) (domain.AirQuality, error) { return f.a, f.err }

type fakeWarnings struct {
	ws     []domain.Warning
	err    error
	region string
	mu     *sync.Mutex
}

func (f *fakeWarnings) Warnings(_ context.Context, region string) ([]domain.Warning, error) {
	f.mu.Lock()
	f.region = region
	f.mu.Unlock()
	return f.ws, f.err
}

type fakeNews struct {
	hs  []domain.Headline
	err error
}

// Headlines answers only for the feed in use in testSettings, so a refresh
// that asks for any other address fails.
func (f fakeNews) Headlines(_ context.Context, url string) ([]domain.Headline, error) {
	if url != testSettings().Feed.URL {
		return nil, fmt.Errorf("asked for %q", url)
	}
	return f.hs, f.err
}

type fakeStore struct {
	saved   []domain.Snapshot
	saveErr error
}

func (f *fakeStore) Load() (domain.Snapshot, error) { return domain.Snapshot{}, nil }

func (f *fakeStore) Save(s domain.Snapshot) error {
	f.saved = append(f.saved, s)
	return f.saveErr
}

type fakeSettingsStore struct {
	rotation domain.Rotation
	feed     domain.Feed
	err      error
}

func (f *fakeSettingsStore) SaveFeed(feed domain.Feed) error {
	f.feed = feed
	return f.err
}

func (f *fakeSettingsStore) Load() (domain.Settings, error) { return domain.Settings{}, nil }

func (f *fakeSettingsStore) SaveRotation(r domain.Rotation) error {
	f.rotation = r
	return f.err
}

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

type recordingLog struct {
	mu    sync.Mutex
	lines []string
}

func (l *recordingLog) Printf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *recordingLog) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.lines)
}
