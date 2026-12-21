// Package filestore keeps the settings file and the data cache as JSON,
// written atomically so a power loss never leaves half a file.
package filestore

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"inkboard/internal/domain"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/atomic"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/infrastructure/jsonkey"
)

const (
	// SnapshotFormat versions the cache file; another version is discarded.
	SnapshotFormat = 1
)

// Settings implements the application's SettingsStore.
type Settings struct {
	path        string
	defaultFeed news.Feed
}

// NewSettings reads and writes the settings file at path; defaultFeed is the
// one feed used when the file lists none.
func NewSettings(path string, defaultFeed news.Feed) Settings {
	return Settings{path: path, defaultFeed: defaultFeed}
}

type settingsFile struct {
	Latitude          *float64      `json:"latitude"`
	Longitude         *float64      `json:"longitude"`
	PlaceName         *string       `json:"placeName"`
	TimeZone          *string       `json:"timeZone"`
	WarningRegion     *string       `json:"warningRegion"`
	Warnings          *string       `json:"warnings"`
	HeadlineCount     *int          `json:"headlineCount"`
	RefreshMinutes    *int          `json:"refreshMinutes"`
	LowBatteryPercent *int          `json:"lowBatteryPercent"`
	Feeds             []feeds.Entry `json:"feeds"`
	Feed              *feeds.Entry  `json:"feed"`
	Units             *string       `json:"units"`
}

// Load reads and validates the settings. Every error names the file; a field
// problem also names the field (FR-028). A missing feed in use means the
// first of the owner's feeds, else the default feed (FR-039). Keys the app no
// longer reads, such as the rotation and layout older versions saved, are
// ignored, so an older file still loads.
func (s Settings) Load() (domain.Settings, error) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return domain.Settings{}, fmt.Errorf("settings file %s: %w", s.path, err)
	}
	var f settingsFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return domain.Settings{}, fmt.Errorf("settings file %s is not valid JSON: %w", s.path, err)
	}
	out, err := f.toDomain()
	if err == nil {
		out.Feed, out.Feeds = f.feeds(s.defaultFeed)
		err = out.Validate()
	}
	if err != nil {
		return domain.Settings{}, fmt.Errorf("settings file %s: %w", s.path, err)
	}
	return out, nil
}

func (f settingsFile) toDomain() (domain.Settings, error) {
	required := []struct {
		name    string
		present bool
	}{
		{"latitude", f.Latitude != nil}, {"longitude", f.Longitude != nil}, {"placeName", f.PlaceName != nil},
		{"timeZone", f.TimeZone != nil},
		{"headlineCount", f.HeadlineCount != nil}, {"refreshMinutes", f.RefreshMinutes != nil},
		{"lowBatteryPercent", f.LowBatteryPercent != nil},
	}
	for _, r := range required {
		if !r.present {
			return domain.Settings{}, fmt.Errorf("%w %s: missing", domain.ErrInvalidSetting, r.name)
		}
	}
	zone, err := time.LoadLocation(*f.TimeZone)
	if err != nil || *f.TimeZone == "" {
		return domain.Settings{}, fmt.Errorf("%w timeZone: unknown zone %q", domain.ErrInvalidSetting, *f.TimeZone)
	}
	warnings, err := f.warnings()
	if err != nil {
		return domain.Settings{}, err
	}
	units, err := f.units()
	if err != nil {
		return domain.Settings{}, err
	}
	return domain.Settings{
		Latitude: *f.Latitude, Longitude: *f.Longitude, PlaceName: *f.PlaceName, Zone: zone,
		WarningRegion: deref(f.WarningRegion), Warnings: warnings, HeadlineCount: *f.HeadlineCount,
		RefreshInterval:   time.Duration(*f.RefreshMinutes) * time.Minute,
		LowBatteryPercent: *f.LowBatteryPercent, Units: units,
	}, nil
}

// warnings is where warnings come from: missing means the Met Office, as
// every file had before the choice existed (FR-053).
func (f settingsFile) warnings() (domain.WarningProvider, error) {
	if f.Warnings == nil {
		return domain.ProviderMetOffice, nil
	}
	p, ok := domain.ParseWarningProvider(*f.Warnings)
	if !ok {
		return p, fmt.Errorf("%w warnings: %q is not one of %s, %s or %s", domain.ErrInvalidSetting, *f.Warnings,
			domain.ProviderMetOffice, domain.ProviderNWS, domain.ProviderNone)
	}
	return p, nil
}

// units is the system the readings are shown in: missing means metric, as
// every file had before the choice existed (FR-054).
func (f settingsFile) units() (domain.Units, error) {
	if f.Units == nil {
		return domain.Metric, nil
	}
	u, ok := domain.ParseUnits(*f.Units)
	if !ok {
		return u, fmt.Errorf("%w units: %q is not one of %s or %s", domain.ErrInvalidSetting, *f.Units, domain.Metric, domain.Imperial)
	}
	return u, nil
}

// deref is a missing optional string as empty.
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// feeds is the feed in use and the owner's own list, with the defaults.
func (f settingsFile) feeds(fallback news.Feed) (news.Feed, []news.Feed) {
	own := feeds.Listed(f.Feeds)
	switch {
	case f.Feed != nil:
		return f.Feed.Feed(), own
	case len(own) > 0:
		return own[0], own
	}
	return fallback, own
}

// SaveFeed rewrites only the feed in use, keeping every other key as written.
func (s Settings) SaveFeed(f news.Feed) error {
	return jsonkey.Set(s.path, "feed", feeds.EntryOf(f))
}

// SaveUnits rewrites only the units in use, keeping every other key as
// written (FR-054).
func (s Settings) SaveUnits(u domain.Units) error {
	return jsonkey.Set(s.path, "units", u.String())
}

// SavePlace writes where the dashboard is, in one step, keeping every other
// key as written; a file not there yet is made (FR-049).
func (s Settings) SavePlace(p domain.Place) error {
	return jsonkey.SetAll(s.path, map[string]any{
		"latitude": p.Latitude, "longitude": p.Longitude, "placeName": p.Name,
		"timeZone": p.Zone, "warnings": p.Warnings.String(), "warningRegion": p.Region,
	})
}

// Snapshots implements the application's SnapshotStore.
type Snapshots struct{ path string }

// NewSnapshots keeps the cache at path.
func NewSnapshots(path string) Snapshots { return Snapshots{path: path} }

type snapshotFile struct {
	Format   int             `json:"format"`
	Snapshot domain.Snapshot `json:"snapshot"`
}

// Load returns the cached snapshot. No cache yet is an empty snapshot with no
// error; an unreadable or foreign cache is an empty snapshot with the error.
func (s Snapshots) Load() (domain.Snapshot, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return domain.Snapshot{}, nil
	}
	if err != nil {
		return domain.Snapshot{}, err
	}
	var f snapshotFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return domain.Snapshot{}, fmt.Errorf("cache %s: %w", s.path, err)
	}
	if f.Format != SnapshotFormat {
		return domain.Snapshot{}, fmt.Errorf("cache %s has format %d, want %d", s.path, f.Format, SnapshotFormat)
	}
	return f.Snapshot, nil
}

// Save replaces the cache.
func (s Snapshots) Save(snap domain.Snapshot) error {
	out, err := json.Marshal(snapshotFile{Format: SnapshotFormat, Snapshot: snap})
	if err != nil {
		return err
	}
	return atomic.Write(s.path, out)
}
