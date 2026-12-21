package shot

import (
	"context"
	"errors"
	"image"
	"testing"
	"time"

	"remarkablepro-common/domain/news"
	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
)

var errDown = errors.New("source down")

type down struct{}

func (down) Weather(context.Context, domain.Settings) (domain.Weather, error) {
	return domain.Weather{}, errDown
}
func (down) Air(context.Context, domain.Settings) (domain.AirQuality, error) {
	return domain.AirQuality{}, errDown
}
func (down) Warnings(context.Context, string) ([]domain.Warning, error) { return nil, errDown }
func (down) Headlines(context.Context, string) ([]news.Headline, error) { return nil, errDown }

type store struct{}

func (store) Load() (domain.Snapshot, error) { return domain.Snapshot{}, nil }
func (store) Save(domain.Snapshot) error     { return nil }

type clock struct{ at time.Time }

func (c clock) Now() time.Time { return c.at }

type quiet struct{}

func (quiet) Printf(string, ...any) {}

// TestDrawPaintsBothLayoutsInOrder holds the two pictures the README and the
// site use: landscape first, then portrait, each the size of its layout,
// drawn even when every source is down.
func TestDrawPaintsBothLayoutsInOrder(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.December, 21, 12, 0, 0, 0, time.UTC)
	r := application.NewRefresher(application.Sources{Weather: down{}, Air: down{}, Warnings: down{}, News: down{}}, store{}, clock{at}, quiet{})
	s := domain.Settings{Latitude: 1, Longitude: 1, PlaceName: "Sample Town", Zone: time.UTC, WarningRegion: "se",
		HeadlineCount: 5, RefreshInterval: 15 * time.Minute, LowBatteryPercent: 20,
		Feed: news.Feed{Name: "Sample News", URL: "https://example.com/1"}}
	shots, err := Draw(context.Background(), s, r, at)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name string
		g    layout.Geometry
	}{{"dashboard-landscape.png", layout.Landscape}, {"dashboard-portrait.png", layout.Portrait}}
	if len(shots) != len(want) {
		t.Fatalf("%d shots, want %d", len(shots), len(want))
	}
	for i, w := range want {
		if shots[i].Name != w.name || shots[i].Image.Bounds() != image.Rect(0, 0, w.g.Width, w.g.Height) {
			t.Errorf("shot %d is %s %v, want %s %dx%d", i, shots[i].Name, shots[i].Image.Bounds(), w.name, w.g.Width, w.g.Height)
		}
	}
}
