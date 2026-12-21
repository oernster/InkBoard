package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func validSettings() Settings {
	return Settings{
		Latitude: 51.5, Longitude: -0.1, PlaceName: "Sample Town", Zone: time.UTC,
		WarningRegion: "se", HeadlineCount: 6, RefreshInterval: 15 * time.Minute,
		LowBatteryPercent: 20, Rotation: RotationUpright,
		Feed:  Feed{"Sample News", "https://example.com/news.xml"},
		Feeds: []Feed{{"Sample News", "https://example.com/news.xml"}, {"Other News", "https://example.org/rss"}},
	}
}

func TestWithFeedLeavesTheOriginalUnchanged(t *testing.T) {
	t.Parallel()
	s := validSettings()
	other := Feed{"Elsewhere", "https://example.net/rss"}
	if got := s.WithFeed(other); got.Feed != other || s.Feed.Name != "Sample News" {
		t.Errorf("WithFeed gave %+v, original now %+v", got.Feed, s.Feed)
	}
}

func TestAnEmptyOwnListIsAllowed(t *testing.T) {
	t.Parallel()
	s := validSettings()
	s.Feeds = nil
	if err := s.Validate(); err != nil {
		t.Fatalf("no feeds of the owner's: %v", err)
	}
}

func TestValidateAcceptsValidSettings(t *testing.T) {
	t.Parallel()
	if err := validSettings().Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestValidateNamesTheBadField(t *testing.T) {
	t.Parallel()
	cases := []struct {
		field  string
		modify func(*Settings)
	}{
		{"latitude", func(s *Settings) { s.Latitude = 91 }},
		{"latitude", func(s *Settings) { s.Latitude = -91 }},
		{"longitude", func(s *Settings) { s.Longitude = 181 }},
		{"longitude", func(s *Settings) { s.Longitude = -181 }},
		{"placeName", func(s *Settings) { s.PlaceName = "  " }},
		{"placeName", func(s *Settings) { s.PlaceName = strings.Repeat("x", maxPlaceNameLength+1) }},
		{"timeZone", func(s *Settings) { s.Zone = nil }},
		{"warningRegion", func(s *Settings) { s.WarningRegion = "" }},
		{"warningRegion", func(s *Settings) { s.WarningRegion = "SE" }},
		{"headlineCount", func(s *Settings) { s.HeadlineCount = MinHeadlines - 1 }},
		{"headlineCount", func(s *Settings) { s.HeadlineCount = MaxHeadlines + 1 }},
		{"refreshMinutes", func(s *Settings) { s.RefreshInterval = MinRefresh - time.Minute }},
		{"refreshMinutes", func(s *Settings) { s.RefreshInterval = MaxRefresh + time.Minute }},
		{"lowBatteryPercent", func(s *Settings) { s.LowBatteryPercent = -1 }},
		{"lowBatteryPercent", func(s *Settings) { s.LowBatteryPercent = maxPercent + 1 }},
		{"rotation", func(s *Settings) { s.Rotation = 90 }},
		{"feeds", func(s *Settings) { s.Feeds = make([]Feed, MaxChoices+1) }},
		{"feeds", func(s *Settings) { s.Feeds = []Feed{{" ", "https://example.com"}} }},
		{"feeds", func(s *Settings) { s.Feeds = []Feed{{strings.Repeat("x", maxFeedNameLength+1), "https://example.com"}} }},
		{"feeds", func(s *Settings) { s.Feeds = append(s.Feeds, s.Feeds[0]) }},
		{"feeds", func(s *Settings) { s.Feeds = []Feed{{"Sample News", "http://example.com/news.xml"}} }},
		{"feed", func(s *Settings) { s.Feed = Feed{} }},
		{"feed", func(s *Settings) { s.Feed.URL = "ftp://example.com" }},
	}
	for _, c := range cases {
		s := validSettings()
		c.modify(&s)
		err := s.Validate()
		if !errors.Is(err, ErrInvalidSetting) {
			t.Errorf("%s: error %v does not wrap ErrInvalidSetting", c.field, err)
			continue
		}
		if !strings.Contains(err.Error(), " "+c.field+":") {
			t.Errorf("%s: error %q does not name the field", c.field, err)
		}
	}
}

func TestRotationFlipsBetweenTheTwoLandscapes(t *testing.T) {
	t.Parallel()
	if got := RotationUpright.Flipped(); got != RotationHalf {
		t.Errorf("90 flipped = %d, want 270", got)
	}
	if got := RotationHalf.Flipped(); got != RotationUpright {
		t.Errorf("270 flipped = %d, want 90", got)
	}
}

func TestWithRotationLeavesTheOriginalUnchanged(t *testing.T) {
	t.Parallel()
	s := validSettings()
	flipped := s.WithRotation(RotationHalf)
	if s.Rotation != RotationUpright || flipped.Rotation != RotationHalf {
		t.Errorf("original %d, copy %d", s.Rotation, flipped.Rotation)
	}
}

func TestLocalFollowsDaylightSaving(t *testing.T) {
	t.Parallel()
	// A fixed-offset zone stands in for a real one: the domain must not load
	// zone files. The conversion is the only behaviour under test.
	summer := time.FixedZone("BST", int(time.Hour/time.Second))
	s := validSettings()
	s.Zone = summer
	instant := time.Date(2026, 7, 1, 15, 53, 0, 0, time.UTC)
	if got := s.Local(instant).Format("15:04"); got != "16:53" {
		t.Errorf("Local = %s, want 16:53", got)
	}
}
