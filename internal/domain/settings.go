// Package domain holds the dashboard's model and rules. It imports the
// standard library only and never reads the clock, files or the network.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"
)

// ErrInvalidSetting wraps every settings validation failure; the message
// names the field so the owner can correct it (FR-028).
var ErrInvalidSetting = errors.New("invalid setting")

// HeadlineLimit is how many headlines the dashboard shows at most in layout
// l, which follows the way the tablet is held (FR-043): the owner's count in
// landscape; in portrait as many as fit (FR-045), which never exceeds
// MaxHeadlines, the most a refresh keeps.
func (s Settings) HeadlineLimit(l surface.Layout) int {
	if l == surface.Portrait {
		return MaxHeadlines
	}
	return s.HeadlineCount
}

// Limits on settings. Refresh bounds keep requests well inside the Open-Meteo
// free daily allowance (NFR-RATE-001).
const (
	MinHeadlines = 5
	MaxHeadlines = 8
	MinRefresh   = 10 * time.Minute
	MaxRefresh   = 60 * time.Minute
	maxLatitude  = 90
	maxLongitude = 180
	maxPercent   = 100
)

// MaxPlaceName is the most characters a place's name may have on the
// screen.
const MaxPlaceName = 40

// Settings is the validated configuration of one dashboard.
type Settings struct {
	Latitude      float64
	Longitude     float64
	PlaceName     string
	Zone          *time.Location
	WarningRegion string
	// Warnings is where warnings come from; WarningRegion is read only for
	// the Met Office (FR-053).
	Warnings          WarningProvider
	HeadlineCount     int
	RefreshInterval   time.Duration
	LowBatteryPercent int
	// Feed is the news feed in use (FR-039); Feeds is the owner's own list,
	// which may be empty (FR-040).
	Feed  news.Feed
	Feeds []news.Feed
	// Units is the system the readings are shown in (FR-054).
	Units Units
}

// WithFeed returns a copy using another feed.
func (s Settings) WithFeed(f news.Feed) Settings {
	s.Feed = f
	return s
}

// WithUnits returns a copy showing its readings in another system.
func (s Settings) WithUnits(u Units) Settings {
	s.Units = u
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
	case len([]rune(s.PlaceName)) > MaxPlaceName:
		return invalid("placeName", "must be at most %d characters", MaxPlaceName)
	case s.Zone == nil:
		return invalid("timeZone", "must name a known zone such as Europe/London")
	case s.Warnings == ProviderMetOffice && !IsRegionCode(s.WarningRegion):
		return invalid("warningRegion", "must be a Met Office region code such as se, got %q", s.WarningRegion)
	case s.HeadlineCount < MinHeadlines || s.HeadlineCount > MaxHeadlines:
		return invalid("headlineCount", "must be between %d and %d, got %d", MinHeadlines, MaxHeadlines, s.HeadlineCount)
	case s.RefreshInterval < MinRefresh || s.RefreshInterval > MaxRefresh:
		return invalid("refreshMinutes", "must be between %v and %v, got %v", MinRefresh, MaxRefresh, s.RefreshInterval)
	case s.LowBatteryPercent < 0 || s.LowBatteryPercent > maxPercent:
		return invalid("lowBatteryPercent", "must be between 0 and %d, got %d", maxPercent, s.LowBatteryPercent)
	}
	if err := s.Feed.Check(); err != nil {
		return invalid("feed", "%v", err)
	}
	if err := news.CheckFeeds(s.Feeds, 0); err != nil {
		return invalid("feeds", "%v", err)
	}
	return nil
}

// Local converts an instant to the configured zone. It is the only place a
// time changes zone (invariant I-3).
func (s Settings) Local(t time.Time) time.Time {
	return t.In(s.Zone)
}

func invalid(field, format string, args ...any) error {
	return fmt.Errorf("%w %s: %s", ErrInvalidSetting, field, fmt.Sprintf(format, args...))
}

// IsRegionCode is whether code has the form of a Met Office region code:
// lower-case letters, at least one.
func IsRegionCode(code string) bool {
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
