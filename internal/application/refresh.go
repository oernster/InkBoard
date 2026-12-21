package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"remarkablepro-display/internal/domain"
)

// SourceTimeout bounds each source's fetch (NFR-NET-002).
const SourceTimeout = 20 * time.Second

// Sources groups the four data sources one refresh reads.
type Sources struct {
	Weather  WeatherSource
	Air      AirSource
	Warnings WarningSource
	News     NewsSource
}

// Refresher runs one refresh cycle.
type Refresher struct {
	sources Sources
	store   SnapshotStore
	clock   Clock
	log     Logger
}

// NewRefresher builds a Refresher from its collaborators.
func NewRefresher(sources Sources, store SnapshotStore, clock Clock, log Logger) Refresher {
	return Refresher{sources: sources, store: store, clock: clock, log: log}
}

// Refresh fetches every source at once and merges each success into prev. A
// source that fails keeps its previous panel, data and fetch time alike, so it
// ages into stale rather than going blank (FR-023). The result is saved.
func (r Refresher) Refresh(ctx context.Context, s domain.Settings, prev domain.Snapshot) domain.Snapshot {
	next := prev
	var mu sync.Mutex
	var wg sync.WaitGroup
	run := func(name string, fetch func(context.Context) error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if p := recover(); p != nil {
					r.log.Printf("source %s panicked: %v", name, p)
				}
			}()
			c, cancel := context.WithTimeout(ctx, SourceTimeout)
			defer cancel()
			if err := fetch(c); err != nil {
				r.log.Printf("source %s failed: %v", name, err)
			}
		}()
	}
	run("weather", func(c context.Context) error {
		w, err := r.sources.Weather.Weather(c, s)
		return r.keep(err, &mu, func(at time.Time) { next.Weather = domain.Fresh(w, at) })
	})
	run("air", func(c context.Context) error {
		a, err := r.sources.Air.Air(c, s)
		return r.keep(err, &mu, func(at time.Time) { next.Air = domain.Fresh(a, at) })
	})
	run("warnings", func(c context.Context) error {
		ws, err := r.sources.Warnings.Warnings(c, s.WarningRegion)
		return r.keep(err, &mu, func(at time.Time) { next.Warnings = domain.Fresh(ws, at) })
	})
	run("news", func(c context.Context) error {
		hs, err := r.sources.News.Headlines(c, s.Feed.URL)
		return r.keep(err, &mu, func(at time.Time) {
			next.News = domain.Fresh(domain.NewestFirst(hs, s.HeadlineCount), at)
		})
	})
	wg.Wait()
	if err := r.store.Save(next); err != nil {
		r.log.Printf("saving snapshot failed: %v", err)
	}
	return next
}

// keep stores a successful result under the lock; a failure is returned for
// logging and leaves the snapshot alone.
func (r Refresher) keep(err error, mu *sync.Mutex, store func(time.Time)) error {
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	store(r.clock.Now())
	return nil
}

// Flip turns the picture through half a turn and records it (FR-031). On a
// failed save the flip still applies for this run and the error is returned.
func Flip(store SettingsStore, s domain.Settings) (domain.Settings, error) {
	flipped := s.WithRotation(s.Rotation.Flipped())
	if err := store.SaveRotation(flipped.Rotation); err != nil {
		return flipped, fmt.Errorf("saving rotation: %w", err)
	}
	return flipped, nil
}

// ChooseFeed puts a feed in use and records it (FR-040). The old feed's
// headlines are dropped from the snapshot so they are never shown under the
// new feed's name; the caller refreshes at once. On a failed save the choice
// still applies for this run and the error is returned.
func ChooseFeed(store SettingsStore, s domain.Settings, snap domain.Snapshot, f domain.Feed) (domain.Settings, domain.Snapshot, error) {
	chosen := s.WithFeed(f)
	snap.News = domain.Panel[[]domain.Headline]{}
	if err := store.SaveFeed(f); err != nil {
		return chosen, snap, fmt.Errorf("saving the feed: %w", err)
	}
	return chosen, snap, nil
}
