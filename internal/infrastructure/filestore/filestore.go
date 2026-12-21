// Package filestore keeps the settings file and the data cache as JSON,
// written atomically so a power loss never leaves half a file.
package filestore

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"remarkablepro-display/internal/domain"
)

const (
	dirMode  = 0o755
	fileMode = 0o644
	// SnapshotFormat versions the cache file; another version is discarded.
	SnapshotFormat = 1
)

// writeAtomic writes through a temporary file in the same directory and
// renames it into place.
func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), fileMode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Settings implements the application's SettingsStore.
type Settings struct {
	path        string
	defaultFeed domain.Feed
}

// NewSettings reads and writes the settings file at path; defaultFeed is the
// one feed used when the file lists none.
func NewSettings(path string, defaultFeed domain.Feed) Settings {
	return Settings{path: path, defaultFeed: defaultFeed}
}

type feedEntry struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type settingsFile struct {
	Latitude          *float64    `json:"latitude"`
	Longitude         *float64    `json:"longitude"`
	PlaceName         *string     `json:"placeName"`
	TimeZone          *string     `json:"timeZone"`
	WarningRegion     *string     `json:"warningRegion"`
	HeadlineCount     *int        `json:"headlineCount"`
	RefreshMinutes    *int        `json:"refreshMinutes"`
	LowBatteryPercent *int        `json:"lowBatteryPercent"`
	Rotation          *int        `json:"rotation"`
	Feeds             []feedEntry `json:"feeds"`
	Feed              *feedEntry  `json:"feed"`
}

// Load reads and validates the settings. Every error names the file; a field
// problem also names the field (FR-028). A missing rotation means upright
// (0); a missing feed in use means the first of the owner's feeds, else the
// default feed (FR-039).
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
		{"timeZone", f.TimeZone != nil}, {"warningRegion", f.WarningRegion != nil},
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
	rotation := domain.RotationUpright
	if f.Rotation != nil {
		rotation = domain.Rotation(*f.Rotation)
	}
	return domain.Settings{
		Latitude: *f.Latitude, Longitude: *f.Longitude, PlaceName: *f.PlaceName, Zone: zone,
		WarningRegion: *f.WarningRegion, HeadlineCount: *f.HeadlineCount,
		RefreshInterval:   time.Duration(*f.RefreshMinutes) * time.Minute,
		LowBatteryPercent: *f.LowBatteryPercent, Rotation: rotation,
	}, nil
}

// feeds is the feed in use and the owner's own list, with the defaults.
func (f settingsFile) feeds(fallback domain.Feed) (domain.Feed, []domain.Feed) {
	own := make([]domain.Feed, len(f.Feeds))
	for i, e := range f.Feeds {
		own[i] = e.domain()
	}
	switch {
	case f.Feed != nil:
		return f.Feed.domain(), own
	case len(own) > 0:
		return own[0], own
	}
	return fallback, own
}

func (e feedEntry) domain() domain.Feed { return domain.Feed{Name: e.Name, URL: e.URL} }

// SaveRotation rewrites only the rotation, keeping every other key as written.
func (s Settings) SaveRotation(r domain.Rotation) error {
	return s.saveKey("rotation", int(r))
}

// SaveFeed rewrites only the feed in use, keeping every other key as written.
func (s Settings) SaveFeed(f domain.Feed) error {
	return s.saveKey("feed", feedEntry{Name: f.Name, URL: f.URL})
}

// saveKey sets one top-level key of the settings file to value.
func (s Settings) saveKey(key string, value any) error {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	fields[key] = encoded
	out, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(s.path, append(out, '\n'))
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
	return writeAtomic(s.path, out)
}
