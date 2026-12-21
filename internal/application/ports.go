// Package application holds the dashboard's use cases and declares the ports
// they need. It depends on the domain and the standard library only.
package application

import (
	"context"
	"time"

	"inkboard/internal/domain"

	"remarkablepro-common/domain/news"
)

// WeatherSource fetches the forecast for the configured place.
type WeatherSource interface {
	Weather(ctx context.Context, s domain.Settings) (domain.Weather, error)
}

// AirSource fetches current air quality for the configured place.
type AirSource interface {
	Air(ctx context.Context, s domain.Settings) (domain.AirQuality, error)
}

// WarningSource fetches the active warnings for the configured place; none
// is an empty slice.
type WarningSource interface {
	Warnings(ctx context.Context, s domain.Settings) ([]domain.Warning, error)
}

// NewsSource fetches the headlines of the news feed at url (FR-018).
type NewsSource interface {
	Headlines(ctx context.Context, url string) ([]news.Headline, error)
}

// BatteryReader reads the tablet's charge state.
type BatteryReader interface {
	Battery() (domain.Battery, error)
}

// SnapshotStore keeps the last good data across restarts.
type SnapshotStore interface {
	Load() (domain.Snapshot, error)
	Save(domain.Snapshot) error
}

// SettingsStore reads the settings file and records a new feed or units in
// use, keeping every other setting as written.
type SettingsStore interface {
	Load() (domain.Settings, error)
	SaveFeed(news.Feed) error
	SaveUnits(domain.Units) error
}

// Clock is the only source of the current time.
type Clock interface {
	Now() time.Time
}

// Logger writes one line to the log.
type Logger interface {
	Printf(format string, args ...any)
}
