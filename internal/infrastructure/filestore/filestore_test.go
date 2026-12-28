package filestore

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"inkboard/internal/domain"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/place"
	"remarkablepro-common/infrastructure/boardsettings"
)

const goodSettings = `{
  "latitude": 51.5074, "longitude": -0.1278, "placeName": "Sample Town",
  "timeZone": "Europe/London", "warningRegion": "se", "headlineCount": 6,
  "refreshMinutes": 15, "lowBatteryPercent": 20, "comment": "kept on rewrite"
}`

// sampleDefault stands in for the composition root's default feed.
var sampleDefault = news.Feed{Name: "Default News", URL: "https://example.com/default.xml"}

func newStore(path string) Settings { return NewSettings(path, sampleDefault) }

func TestSettingsFeedsDefaultAndChoose(t *testing.T) {
	t.Parallel()
	listed := `"feeds": [{"name": "One", "url": "https://example.com/1"}, {"name": "Two", "url": "https://example.com/2"}], "comment"`
	chosen := `"feed": {"name": "Elsewhere", "url": "https://example.net/rss"}, "comment"`
	cases := []struct {
		name, content, inUse string
		count                int
	}{
		{"neither", goodSettings, "Default News", 0},
		{"list, no choice", strings.Replace(goodSettings, `"comment"`, listed, 1), "One", 2},
		{"choice from outside the list", strings.Replace(goodSettings, `"comment"`, strings.Replace(chosen, `"comment"`, listed, 1), 1), "Elsewhere", 2},
		{"choice, no list", strings.Replace(goodSettings, `"comment"`, chosen, 1), "Elsewhere", 0},
	}
	for _, c := range cases {
		s, err := newStore(writeFile(t, c.content)).Load()
		if err != nil || s.Feed.Name != c.inUse || len(s.Feeds) != c.count {
			t.Errorf("%s: in use %q of %d, err %v", c.name, s.Feed.Name, len(s.Feeds), err)
		}
	}
	bad := strings.Replace(goodSettings, `"comment"`, `"feed": {"name": "Plain", "url": "http://example.com"}, "comment"`, 1)
	if _, err := newStore(writeFile(t, bad)).Load(); !errors.Is(err, domain.ErrInvalidSetting) || !strings.Contains(err.Error(), "feed") {
		t.Errorf("a feed without https gave %v", err)
	}
}

func TestSaveFeedKeepsOtherKeys(t *testing.T) {
	t.Parallel()
	p := writeFile(t, goodSettings)
	store := newStore(p)
	want := news.Feed{Name: `Two "B"`, URL: "https://example.com/2"}
	if err := store.SaveFeed(want); err != nil {
		t.Fatalf("SaveFeed: %v", err)
	}
	s, err := store.Load()
	if err != nil || s.Feed != want {
		t.Fatalf("reloaded in use %+v, err %v", s.Feed, err)
	}
	if raw, _ := os.ReadFile(p); !strings.Contains(string(raw), "kept on rewrite") {
		t.Error("unknown key was dropped")
	}
	if err := newStore(writeFile(t, "[1]")).SaveFeed(want); err == nil {
		t.Error("non-object file accepted")
	}
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSettingsLoadAppliesDefaultsAndZone(t *testing.T) {
	t.Parallel()
	s, err := newStore(writeFile(t, goodSettings)).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if s.Zone.String() != "Europe/London" || s.RefreshInterval != 15*time.Minute || s.PlaceName != "Sample Town" {
		t.Errorf("settings %+v", s)
	}
}

// An older version saved a rotation and a layout; a file holding them, with
// any value, must still load now that the tablet's turn decides both.
func TestAnOlderFileWithRotationAndLayoutStillLoads(t *testing.T) {
	t.Parallel()
	old := strings.Replace(goodSettings, `"comment"`, `"rotation": 180, "layout": "portrait", "comment"`, 1)
	if s, err := newStore(writeFile(t, old)).Load(); err != nil || s.PlaceName != "Sample Town" {
		t.Fatalf("older file gave %+v, %v", s, err)
	}
}

func TestSettingsErrorsNameTheFileAndField(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"missing field": strings.Replace(goodSettings, `"headlineCount": 6,`, "", 1),
		"unknown zone":  strings.Replace(goodSettings, "Europe/London", "Mars/Olympus", 1),
		"empty zone":    strings.Replace(goodSettings, "Europe/London", "", 1),
		"invalid value": strings.Replace(goodSettings, `"headlineCount": 6`, `"headlineCount": 99`, 1),
		"no region":     strings.Replace(goodSettings, `"warningRegion": "se",`, "", 1),
		"bad warnings":  strings.Replace(goodSettings, `"comment"`, `"warnings": "bbc", "comment"`, 1),
	}
	fields := map[string]string{
		"missing field": "headlineCount", "unknown zone": "timeZone", "empty zone": "timeZone",
		"invalid value": "headlineCount", "no region": "warningRegion", "bad warnings": "warnings",
	}
	for name, content := range cases {
		p := writeFile(t, content)
		_, err := newStore(p).Load()
		if !errors.Is(err, domain.ErrInvalidSetting) || !strings.Contains(err.Error(), p) || !strings.Contains(err.Error(), fields[name]) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestSettingsMissingOrBrokenFileNamesThePath(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "absent.json")
	if _, err := newStore(missing).Load(); err == nil || !strings.Contains(err.Error(), missing) {
		t.Errorf("missing err = %v", err)
	}
	broken := writeFile(t, "{not json")
	if _, err := newStore(broken).Load(); err == nil || !strings.Contains(err.Error(), "not valid JSON") {
		t.Errorf("broken err = %v", err)
	}
}

func TestSnapshotsRoundTrip(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "cache", "snapshot.json")
	store := NewSnapshots(p)
	empty, err := store.Load()
	if err != nil || empty.Weather.HasData {
		t.Fatalf("no cache yet must be empty with no error: %+v %v", empty, err)
	}
	at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	snap := domain.Snapshot{
		Weather: domain.Fresh(domain.Weather{Current: domain.Current{TemperatureC: 7.2}}, at),
		News:    domain.Fresh([]news.Headline{{Title: "t", Published: at}}, at),
	}
	if err := store.Save(snap); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := store.Load()
	if err != nil || got.Weather.Value.Current.TemperatureC != 7.2 || !got.News.FetchedAt.Equal(at) || got.Air.HasData {
		t.Errorf("round trip %+v err %v", got, err)
	}
}

func TestSnapshotsRejectBrokenOrForeignCache(t *testing.T) {
	t.Parallel()
	broken := filepath.Join(t.TempDir(), "s.json")
	_ = os.WriteFile(broken, []byte("{"), 0o644)
	if _, err := NewSnapshots(broken).Load(); err == nil {
		t.Error("broken cache accepted")
	}
	foreign := filepath.Join(t.TempDir(), "s.json")
	b, _ := json.Marshal(map[string]any{"format": SnapshotFormat + 1})
	_ = os.WriteFile(foreign, b, 0o644)
	if _, err := NewSnapshots(foreign).Load(); err == nil {
		t.Error("foreign format accepted")
	}
	dir := t.TempDir()
	if _, err := NewSnapshots(dir).Load(); err == nil {
		t.Error("a directory in place of the cache must be an error")
	}
}

// TestSavePlaceWritesWhereAndKeepsTheRest writes a US place over the sample
// file; it reloads with NWS warnings and no region needed (FR-049, FR-053).
func TestSavePlaceWritesWhereAndKeepsTheRest(t *testing.T) {
	t.Parallel()
	p := writeFile(t, goodSettings)
	want := place.Place{Latitude: 40.7484, Longitude: -73.9967, Name: "New York City", Zone: "America/New_York", Warnings: place.NWS}
	if err := newStore(p).SavePlace(want); err != nil {
		t.Fatal(err)
	}
	s, err := newStore(p).Load()
	if err != nil || s.Latitude != want.Latitude || s.PlaceName != want.Name || s.Zone.String() != want.Zone ||
		s.Warnings != place.NWS || s.HeadlineCount != 6 {
		t.Fatalf("reloaded %+v, %v", s, err)
	}
	if raw, _ := os.ReadFile(p); !strings.Contains(string(raw), "kept on rewrite") {
		t.Error("unknown key was dropped")
	}
}

// TestAFileWithoutWarningsMeansTheMetOffice loads the sample file, written
// before the warnings key existed.
func TestAFileWithoutWarningsMeansTheMetOffice(t *testing.T) {
	t.Parallel()
	s, err := newStore(writeFile(t, goodSettings)).Load()
	if err != nil || s.Warnings != place.MetOffice || s.WarningRegion != "se" {
		t.Fatalf("%+v, %v", s, err)
	}
}

// TestANewFileFromTheSharedModuleLoads reads a file made for a
// program that sets the dashboard up: it gives every key this app requires and starts as the sample file does.
func TestANewFileFromTheSharedModuleLoads(t *testing.T) {
	t.Parallel()
	for _, p := range []place.Place{
		{Latitude: 51.5, Longitude: -0.14, Name: "Westminster", Zone: "Europe/London", Warnings: place.MetOffice, Region: "se"},
		{Latitude: 48.85, Longitude: 2.35, Name: "Paris", Zone: "Europe/Paris", Warnings: place.None},
	} {
		raw, err := boardsettings.New(p)
		if err != nil {
			t.Fatal(err)
		}
		got, err := newStore(writeFile(t, string(raw))).Load()
		if err != nil {
			t.Fatalf("%s: %v", p.Name, err)
		}
		sample, err := newStore(filepath.Join("..", "..", "..", "settings.example.json")).Load()
		if err != nil {
			t.Fatal(err)
		}
		if got.PlaceName != p.Name || got.Zone.String() != p.Zone || got.Warnings != p.Warnings || got.WarningRegion != p.Region ||
			got.HeadlineCount != sample.HeadlineCount || got.RefreshInterval != sample.RefreshInterval || got.LowBatteryPercent != sample.LowBatteryPercent {
			t.Errorf("%+v", got)
		}
	}
}
