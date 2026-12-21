// Package domain holds the dashboard's model and rules. It imports the
// standard library only and never reads the clock, files or the network.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrInvalidSetting wraps every settings validation failure; the message
// names the field so the owner can correct it (FR-028).
var ErrInvalidSetting = errors.New("invalid setting")

// Rotation is the angle the landscape picture is turned on the landscape
// drawing surface: upright; half a turn for a tablet held the other way up
// (FR-030).
type Rotation int

const (
	RotationUpright Rotation = 0
	RotationHalf    Rotation = 180
	fullTurn                 = 360
	halfTurn                 = 180
)

// Flipped turns the picture through half a turn (FR-031).
func (r Rotation) Flipped() Rotation {
	return Rotation((int(r) + halfTurn) % fullTurn)
}

// Limits on settings. Refresh bounds keep requests well inside the Open-Meteo
// free daily allowance (NFR-RATE-001).
const (
	MinHeadlines       = 5
	MaxHeadlines       = 8
	MinRefresh         = 10 * time.Minute
	MaxRefresh         = 60 * time.Minute
	maxLatitude        = 90
	maxLongitude       = 180
	maxPercent         = 100
	maxPlaceNameLength = 40
)

// Settings is the validated configuration of one dashboard.
type Settings struct {
	Latitude          float64
	Longitude         float64
	PlaceName         string
	Zone              *time.Location
	WarningRegion     string
	HeadlineCount     int
	RefreshInterval   time.Duration
	LowBatteryPercent int
	Rotation          Rotation
	// Feed is the news feed in use (FR-039); Feeds is the owner's own list,
	// which may be empty (FR-040).
	Feed  Feed
	Feeds []Feed
}

// WithFeed returns a copy using another feed.
func (s Settings) WithFeed(f Feed) Settings {
	s.Feed = f
	return s
}

// Validate reports the first invalid field; nil when every field is usable.
func (s Settings) Validate() error {
	switch {
	case s.Latitude < -maxLatitude || s.Latitude > maxLatitude:
		return invalid("latitude", "must be between %d and %d, got %v", -maxLatitude, maxLatitude, s.Latitude)
	case s.Longitude < -maxLongitude || s.Longitude > maxLongitude:
		return invalid("longitude", "must be between %d and %d, got %v", -maxLongitude, maxLongitude, s.Longitude)
	case strings.TrimSpace(s.PlaceName) == "":
		return invalid("placeName", "must not be empty")
	case len([]rune(s.PlaceName)) > maxPlaceNameLength:
		return invalid("placeName", "must be at most %d characters", maxPlaceNameLength)
	case s.Zone == nil:
		return invalid("timeZone", "must name a known zone such as Europe/London")
	case !isRegionCode(s.WarningRegion):
		return invalid("warningRegion", "must be a Met Office region code such as se, got %q", s.WarningRegion)
	case s.HeadlineCount < MinHeadlines || s.HeadlineCount > MaxHeadlines:
		return invalid("headlineCount", "must be between %d and %d, got %d", MinHeadlines, MaxHeadlines, s.HeadlineCount)
	case s.RefreshInterval < MinRefresh || s.RefreshInterval > MaxRefresh:
		return invalid("refreshMinutes", "must be between %v and %v, got %v", MinRefresh, MaxRefresh, s.RefreshInterval)
	case s.LowBatteryPercent < 0 || s.LowBatteryPercent > maxPercent:
		return invalid("lowBatteryPercent", "must be between 0 and %d, got %d", maxPercent, s.LowBatteryPercent)
	case s.Rotation != RotationUpright && s.Rotation != RotationHalf:
		return invalid("rotation", "must be %d or %d, got %d", RotationUpright, RotationHalf, s.Rotation)
	}
	if err := s.Feed.Check(); err != nil {
		return invalid("feed", "%v", err)
	}
	if err := CheckFeeds(s.Feeds, 0); err != nil {
		return invalid("feeds", "%v", err)
	}
	return nil
}

// Local converts an instant to the configured zone. It is the only place a
// time changes zone (invariant I-3).
func (s Settings) Local(t time.Time) time.Time {
	return t.In(s.Zone)
}

// WithRotation returns a copy holding a new rotation.
func (s Settings) WithRotation(r Rotation) Settings {
	s.Rotation = r
	return s
}

func invalid(field, format string, args ...any) error {
	return fmt.Errorf("%w %s: %s", ErrInvalidSetting, field, fmt.Sprintf(format, args...))
}

func isRegionCode(code string) bool {
	if code == "" {
		return false
	}
	for _, r := range code {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}
