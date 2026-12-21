// Package application holds the dashboard's use cases and declares the ports
// they need. It depends on the domain and the standard library only.
package application

import (
	"context"
	"time"

	"remarkablepro-display/internal/domain"
)

// WeatherSource fetches the forecast for the configured place.
type WeatherSource interface {
	Weather(ctx context.Context, s domain.Settings) (domain.Weather, error)
}

// AirSource fetches current air quality for the configured place.
type AirSource interface {
	Air(ctx context.Context, s domain.Settings) (domain.AirQuality, error)
}

// WarningSource fetches active warnings for a region; none is an empty slice.
type WarningSource interface {
	Warnings(ctx context.Context, region string) ([]domain.Warning, error)
}

// NewsSource fetches the headlines of the news feed at url (FR-018).
type NewsSource interface {
	Headlines(ctx context.Context, url string) ([]domain.Headline, error)
}

// ArticleSource reads a story's text from its web page as paragraphs, in
// order (FR-034); a page with no article text gives none and no error.
type ArticleSource interface {
	Article(ctx context.Context, link string) ([]string, error)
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

// SettingsStore reads the settings file and records a new rotation or a new
// feed in use, each keeping every other setting as written.
type SettingsStore interface {
	Load() (domain.Settings, error)
	SaveRotation(domain.Rotation) error
	SaveFeed(domain.Feed) error
}

// Clock is the only source of the current time.
type Clock interface {
	Now() time.Time
}

// Logger writes one line to the log.
type Logger interface {
	Printf(format string, args ...any)
}
