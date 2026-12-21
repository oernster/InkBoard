package paint

import (
	"bytes"
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"

	"remarkablepro-common/ui/screens"
)

// Run with -update to rewrite the golden images after a deliberate change,
// then look at them before keeping them.
var update = flag.Bool("update", false, "rewrite the golden images")

var sampleAt = time.Date(2026, 12, 21, 14, 5, 0, 0, time.UTC)

func sampleSettings() domain.Settings {
	return domain.Settings{
		Latitude: 51.5, Longitude: -0.1, PlaceName: "Sample Town", Zone: time.UTC,
		WarningRegion: "se", HeadlineCount: 6, RefreshInterval: 15 * time.Minute,
		LowBatteryPercent: 20,
		Feed:              news.Feed{Name: "BBC News", URL: "https://example.com/news.xml"},
	}
}

func sampleSnapshot(headlines int, warnings bool) domain.Snapshot {
	var w domain.Weather
	w.Current = domain.Current{TemperatureC: 7.2, Code: 2, IsDay: true, WindKmh: 18, WindFromDegrees: 225, HumidityPercent: 82, PressureHPa: 1012}
	codes := []int{2, 0, 61, 80, 71, 95, 45}
	for d := 0; d < len(codes); d++ {
		day := time.Date(2026, 12, 21+d, 0, 0, 0, 0, time.UTC)
		w.Days = append(w.Days, domain.Day{
			Date: day, MaxC: float64(9 - d), MinC: float64(4 - d), Code: codes[d],
			Sunrise: day.Add(8*time.Hour + 3*time.Minute), Sunset: day.Add(15*time.Hour + 53*time.Minute),
			UVMax: 0.6, MoonPhase: 0.4,
		})
	}
	for h := 0; h < 30; h++ {
		rain := 0
		if h > 4 && h < 9 {
			rain = h * 8
		}
		temp := 6 + 3*float64((h%12)-6)/6
		w.Hours = append(w.Hours, domain.Hour{Time: sampleAt.Truncate(time.Hour).Add(time.Duration(h) * time.Hour), TemperatureC: temp, RainChancePercent: rain})
	}
	var hs []news.Headline
	for i := 0; i < headlines; i++ {
		hs = append(hs, news.Headline{
			Title:       "Sample headline number for the layout test that runs long",
			Description: "The description sits beneath the headline and may wrap to a second line before it is cut short.",
		})
	}
	snap := domain.Snapshot{
		Weather: domain.Fresh(w, sampleAt),
		Air:     domain.Fresh(domain.AirQuality{EAQI: 24, PM25: 4.1, PM10: 6, NitrogenDioxide: 12.7, SulphurDioxide: 1.3}, sampleAt),
		News:    domain.Fresh(hs, sampleAt),
	}
	if warnings {
		snap.Warnings = domain.Fresh([]domain.Warning{{Level: domain.WarningYellow, Title: "Yellow warning of ice affecting a sample region with a long name"}}, sampleAt)
	}
	return snap
}

// layouts are both geometries, for the checks every layout must pass.
var layouts = []layout.Geometry{layout.Landscape, layout.Portrait}

func painter(t *testing.T) *Painter { return painterIn(t, layout.Landscape) }

func painterIn(t *testing.T, g layout.Geometry) *Painter {
	t.Helper()
	p, err := New(g)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return p
}

// roundTrip is the one-step rounding a partly transparent pixel picks up on
// its way through PNG's un-premultiplied storage (measured: the icon showed
// differences of exactly 1 of 255 and nothing more).
const roundTrip = 1

// golden compares a frame with testdata/<name>.png; with -update it rewrites
// the file instead.
func golden(t *testing.T, name string, img *image.RGBA) {
	t.Helper()
	path := filepath.Join("testdata", name+".png")
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("golden %s missing; run with -update and inspect it: %v", path, err)
	}
	defer f.Close()
	want, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if want.Bounds() != img.Bounds() {
		t.Fatalf("%s: size %v, want %v", name, img.Bounds(), want.Bounds())
	}
	diff, worst := 0, uint32(0)
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			// Compare at the 8 bits a channel holds in the file: PNG stores
			// colour un-premultiplied, so 16-bit values differ in their low
			// bits wherever a pixel is partly transparent.
			r1, g1, b1, a1 := img.At(x, y).RGBA()
			r2, g2, b2, a2 := want.At(x, y).RGBA()
			d := max(absDiff(r1>>8, r2>>8), absDiff(g1>>8, g2>>8), absDiff(b1>>8, b2>>8), absDiff(a1>>8, a2>>8))
			if d > roundTrip {
				diff++
				worst = max(worst, d)
			}
		}
	}
	if diff > 0 {
		t.Errorf("%s: %d pixels differ from the golden image; largest channel difference %d of 255", name, diff, worst)
	}
}

func TestDashboardMatchesGolden(t *testing.T) {
	p := painter(t)
	full := application.ComposeView(sampleSettings(), surface.Landscape, sampleSnapshot(6, true), domain.Battery{Percent: 97, Charging: true}, nil, sampleAt)
	golden(t, "dashboard", p.Dashboard(full))

	eight := sampleSettings()
	eight.HeadlineCount = domain.MaxHeadlines
	stale := application.ComposeView(eight, surface.Landscape, sampleSnapshot(domain.MaxHeadlines, false), domain.Battery{Percent: 12}, nil, sampleAt.Add(2*time.Hour))
	golden(t, "dashboard-stale-eight", p.Dashboard(stale))

	empty := application.ComposeView(sampleSettings(), surface.Landscape, domain.Snapshot{}, domain.Battery{}, os.ErrNotExist, sampleAt)
	golden(t, "dashboard-empty", p.Dashboard(empty))
}

func TestFaultMatchesGolden(t *testing.T) {
	p := painter(t)
	golden(t, "fault", p.Fault("Settings need attention", "settings file /home/root/.config/example/settings.json: invalid setting headlineCount: 99 is outside 5 to 8"))
}

func TestFooterTextClearsTheWidestBattery(t *testing.T) {
	t.Parallel()
	for _, g := range layouts {
		c := painterIn(t, g).newFrame()
		battery := c.batteryBox("100%")
		for _, updated := range []string{application.NotUpdated, application.UpdatedPrefix + application.ClockSample} {
			end := g.Footer.Min.X + layout.Pad + c.TextWidth(updated, layout.UpdatedPx, false)
			if end+batteryGap > battery.Min.X-nubW {
				t.Errorf("%s: %q ends at %d; the battery starts at %d", g.Layout, updated, end, battery.Min.X-nubW)
			}
		}
	}
}

func TestMenuMatchesGoldenAndEveryLabelFitsItsButton(t *testing.T) {
	golden(t, "menu", painter(t).Menu())
	for _, g := range layouts {
		c := painterIn(t, g).newFrame()
		for label, r := range map[string]image.Rectangle{
			MenuFeedsLabel: g.Menu[layout.MenuFeeds], MenuCloseLabel: g.Menu[layout.MenuClose], MenuBackLabel: g.Menu[layout.MenuBack],
		} {
			if w := c.TextWidth(label, screens.MenuPx, true); w > r.Dx()-2*layout.Pad {
				t.Errorf("%s: %q is %d wide in a %d button", g.Layout, label, w, r.Dx())
			}
		}
	}
}

func TestAPainterAnswersItsOwnGeometry(t *testing.T) {
	t.Parallel()
	for _, g := range layouts {
		if got := painterIn(t, g).Geometry(); got.Layout != g.Layout || got.Width != g.Width {
			t.Errorf("painter for %s answers %s %d wide", g.Layout, got.Layout, got.Width)
		}
	}
}

func TestChoiceScreensMatchGoldensAtTheirLargest(t *testing.T) {
	if screens.ChoiceSlots < news.MaxChoices {
		t.Fatalf("a choice screen holds %d, the rule allows %d", screens.ChoiceSlots, news.MaxChoices)
	}
	categories := []string{catalogue.OwnFeeds, "Top stories", "UK", "World", "Technology", "Science", "Sport", "Business"}
	if len(categories) != news.MaxChoices {
		t.Fatalf("the golden needs %d choices, the most a screen shows", news.MaxChoices)
	}
	p := painter(t)
	golden(t, "choices-categories", p.Choices(catalogue.Title, categories, 5))
	golden(t, "choices-feeds", p.Choices("Science", []string{"Sample Science", "A feed whose name is far too long to fit on its button", "Other Science"}, -1))
	for _, g := range layouts {
		if w := p.newFrame().TextWidth(catalogue.Title, screens.ChoiceTitlePx, true); w > g.Width {
			t.Errorf("%s: the title is %d wide", g.Layout, w)
		}
	}
}

func TestIconMatchesGoldenAndIsTransparentAtTheCorners(t *testing.T) {
	icon := painter(t).Icon(512)
	golden(t, "icon", icon)
	if a := icon.RGBAAt(0, 0).A; a != 0 {
		t.Errorf("corner alpha %d, want transparent", a)
	}
}

func TestFrameSizeIsTheLayouts(t *testing.T) {
	t.Parallel()
	for _, g := range layouts {
		img := painterIn(t, g).Fault("t", "d")
		if img.Bounds().Dx() != g.Width || img.Bounds().Dy() != g.Height {
			t.Errorf("%s: frame %v", g.Layout, img.Bounds())
		}
	}
}

func TestEveryConditionDraws(t *testing.T) {
	t.Parallel()
	p := painter(t)
	for cond := domain.ConditionUnknown; cond <= domain.ConditionThunder; cond++ {
		for _, day := range []bool{true, false} {
			c := p.newFrame()
			c.weather(cond, day, float64(layout.Landscape.Width/2), float64(layout.Landscape.Height/2), 1)
			if blank(c.Img) {
				t.Errorf("%v (day %v) drew nothing", cond, day)
			}
		}
	}
}

func TestLongestDateClearsTheSunTimes(t *testing.T) {
	t.Parallel()
	c := painter(t).newFrame()
	const longest = "Wednesday 30 September 2026"
	room := layout.Landscape.Header.Max.X - sunFromRight - sunRadiusSmall - sunTextGap - (layout.Landscape.Header.Min.X + dateX)
	size := c.fitSize(longest, room, layout.DatePx)
	if got := c.TextWidth(longest, size, false); got > room || size < layout.MinReadingPx {
		t.Errorf("size %d gives width %d for room %d", size, got, room)
	}
	if c.fitSize("Mon", room, layout.DatePx) != layout.DatePx {
		t.Error("a short date must keep the full size")
	}
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

func blank(img *image.RGBA) bool {
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0xff || img.Pix[i+1] != 0xff || img.Pix[i+2] != 0xff {
			return false
		}
	}
	return true
}
