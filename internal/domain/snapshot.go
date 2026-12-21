package domain

import (
	"time"

	"remarkablepro-common/domain/news"
)

// StaleAfterCycles is how many refresh intervals data may age before it is
// marked stale (FR-003).
const StaleAfterCycles = 2

// Panel is one source's latest good data and when it was fetched. A zero
// Panel has no data yet (FR-024).
type Panel[T any] struct {
	Value     T
	FetchedAt time.Time
	HasData   bool
}

// Fresh returns a panel holding newly fetched data.
func Fresh[T any](value T, at time.Time) Panel[T] {
	return Panel[T]{Value: value, FetchedAt: at, HasData: true}
}

// Stale reports whether the data is older than StaleAfterCycles intervals.
// A panel with no data is not stale; it is empty.
func (p Panel[T]) Stale(now time.Time, interval time.Duration) bool {
	return p.HasData && now.Sub(p.FetchedAt) > StaleAfterCycles*interval
}

// Snapshot is the latest good data from every source.
type Snapshot struct {
	Weather  Panel[Weather]
	Air      Panel[AirQuality]
	Warnings Panel[[]Warning]
	News     Panel[[]news.Headline]
}

// LastUpdate is the most recent fetch across all panels; zero when none.
func (s Snapshot) LastUpdate() time.Time {
	var last time.Time
	for _, t := range []time.Time{s.Weather.FetchedAt, s.Air.FetchedAt, s.Warnings.FetchedAt, s.News.FetchedAt} {
		if t.After(last) {
			last = t
		}
	}
	return last
}

// AnyStale reports whether any panel holding data is stale.
func (s Snapshot) AnyStale(now time.Time, interval time.Duration) bool {
	return s.Weather.Stale(now, interval) || s.Air.Stale(now, interval) ||
		s.Warnings.Stale(now, interval) || s.News.Stale(now, interval)
}
