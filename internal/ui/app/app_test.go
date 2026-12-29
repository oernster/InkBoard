package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"sync"
	"testing"
	"time"

	"inkboard/internal/application"
	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"

	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"
)

var (
	errDown = errors.New("down")
	// geo is the layout the tests' screen starts in.
	geo     = layout.Landscape
	menuTap = geo.OnScreen(image.Pt(geo.MenuControl.Min.X+1, geo.MenuControl.Min.Y+1))
	now     = time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
)

// inPortrait starts the screen held portrait.
func inPortrait(d *Deps) { d.Screen.(*testkit.Screen).Hold(surface.Portrait) }

// fakePainter labels frames by writing their kind into the pixels; each frame
// takes the shape of the painter's geometry, so the screen can tell which
// layout it was drawn in. headlines is how many headlines the dashboard view
// it last drew held.
type fakePainter struct {
	g                layout.Geometry
	panicOnDashboard bool
	headlines        *int
}

// in is the painter p drawing in geometry g.
func (p fakePainter) in(g layout.Geometry) fakePainter { p.g = g; return p }

func (p fakePainter) frame(kind string) *image.RGBA {
	return &image.RGBA{Pix: []byte(kind), Rect: image.Rect(0, 0, p.g.Width, p.g.Height)}
}

func (p fakePainter) Geometry() layout.Geometry { return p.g }
func (p fakePainter) Shared() screens.Geometry  { return p.g.Geometry }

func (p fakePainter) Dashboard(v application.DashboardView) *image.RGBA {
	if p.panicOnDashboard {
		panic("paint bug")
	}
	if p.headlines != nil {
		*p.headlines = len(v.News.Headlines)
	}
	return p.frame("dashboard:" + v.Updated)
}
func (p fakePainter) Fault(title, detail string) *image.RGBA {
	return p.frame("fault:" + title + ":" + detail)
}

// Menu frames read "menu", else what is wrong with the page under it.
func (p fakePainter) Menu(under *image.RGBA) *image.RGBA {
	if kind := string(under.Pix); under.Rect.Size() != image.Pt(p.g.Width, p.g.Height) || strings.HasPrefix(kind, menuFrame) {
		return p.frame("over " + kind)
	}
	return p.frame(menuFrame)
}

func (p fakePainter) Licence(v story.View, page int) *image.RGBA {
	return p.frame(fmt.Sprintf("licence:%s:%d", v.Title, page))
}
func (p fakePainter) About(a screens.About) *image.RGBA { return p.frame("about:" + a.Title) }

// Story frames read "story:<title>:<page>:<note>". Each paragraph is a page
// in landscape; portrait, being taller, holds two.
func (p fakePainter) Story(v story.View, page int) *image.RGBA {
	return p.frame(fmt.Sprintf("story:%s:%d:%s", v.Title, page, v.Note))
}

// Choice screen frames read "choices:<title>:<marked>".
func (p fakePainter) Choices(title string, _ []string, marked int) *image.RGBA {
	return p.frame(fmt.Sprintf("choices:%s:%d", title, marked))
}
func (p fakePainter) StoryPages(v story.View) int {
	n := len(v.Body)
	if p.g.Layout == surface.Portrait {
		n = (n + 1) / 2
	}
	return max(n, 1)
}

const menuFrame = "menu"

// centre is a tap in the middle of a button.
func centre(r image.Rectangle) image.Point { return image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2) }

type settingsStore struct {
	s       domain.Settings
	err     error
	saves   int
	saveErr error
	feed    news.Feed
	units   domain.Units
}

func (f *settingsStore) SaveUnits(u domain.Units) error {
	f.units = u
	f.saves++
	return f.saveErr
}

func (f *settingsStore) SaveFeed(feed news.Feed) error {
	f.feed = feed
	f.saves++
	return f.saveErr
}

func (f *settingsStore) Load() (domain.Settings, error) { return f.s, f.err }

type snapshots struct {
	snap domain.Snapshot
	err  error
}

func (f snapshots) Load() (domain.Snapshot, error) { return f.snap, f.err }
func (snapshots) Save(domain.Snapshot) error       { return nil }

type battery struct{ err error }

func (b battery) Battery() (domain.Battery, error) { return domain.Battery{Percent: 50}, b.err }

type clock struct{}

func (clock) Now() time.Time { return now }

type log struct {
	mu    sync.Mutex
	lines []string
}

func (l *log) Printf(f string, a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(f, a...))
}
func (l *log) text() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

type headlines struct{}

func (headlines) Headlines(context.Context, string) ([]news.Headline, error) { return nil, errDown }

type weather struct{}

func (weather) Weather(context.Context, domain.Settings) (domain.Weather, error) {
	return domain.Weather{}, nil
}

type air struct{}

func (air) Air(context.Context, domain.Settings) (domain.AirQuality, error) {
	return domain.AirQuality{}, errDown
}

type warnings struct{}

func (warnings) Warnings(context.Context, domain.Settings) ([]domain.Warning, error) {
	return nil, errDown
}

func validSettings() domain.Settings {
	return domain.Settings{Latitude: 1, Longitude: 1, PlaceName: "Sample Town", Zone: time.UTC, WarningRegion: "se",
		HeadlineCount: 5, RefreshInterval: 15 * time.Minute, LowBatteryPercent: 20,
		Feed: news.Feed{Name: "Sample News", URL: "https://example.com/1"}}
}

type rig struct {
	screen   *testkit.Screen
	settings *settingsStore
	log      *log
	ticks    chan time.Time
	waits    chan time.Duration
	done     chan struct{}
	cancel   context.CancelFunc
}

// start runs the app against fakes, with p drawing in each layout; each
// option may change the collaborators before the run begins.
func start(t *testing.T, st *settingsStore, p fakePainter, bat battery, snap snapshots, showErr error, options ...func(*Deps)) *rig {
	t.Helper()
	r := &rig{screen: testkit.NewScreen(geo.Layout), settings: st, log: &log{}, ticks: make(chan time.Time), waits: make(chan time.Duration, 8), done: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.screen.ShowErr = showErr
	refresher := application.NewRefresher(application.Sources{Weather: weather{}, Air: air{}, Warnings: warnings{}, News: headlines{}}, snap, clock{}, r.log)
	d := Deps{Settings: st, Snapshots: snap, Battery: bat, Refresher: refresher, Clock: clock{}, Log: r.log,
		Painters: Painters{Landscape: p.in(layout.Landscape), Portrait: p.in(layout.Portrait)},
		Screen:   r.screen, After: func(d time.Duration) <-chan time.Time { r.waits <- d; return r.ticks },
		Awake: (&testkit.Holds{}).Hold}
	for _, option := range options {
		option(&d)
	}
	a := New(d)
	go func() { a.Run(ctx); close(r.done) }()
	t.Cleanup(func() { cancel(); <-r.done })
	return r
}

func TestRunShowsCacheThenRefreshesOnTheInterval(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{}, battery{}, snapshots{err: errDown}, nil)
	if got := r.screen.Wait(t); got.Kind != "dashboard:"+application.NotUpdated {
		t.Errorf("first frame %q", got.Kind)
	}
	if d := <-r.waits; d != 0 {
		t.Errorf("first refresh waits %v, want at once", d)
	}
	r.ticks <- now
	if got := r.screen.Wait(t); got.Kind != "dashboard:Updated 09:00" {
		t.Errorf("refreshed frame %q", got.Kind)
	}
	if d := <-r.waits; d != validSettings().RefreshInterval {
		t.Errorf("next refresh waits %v", d)
	}
	r.screen.Close()
	<-r.done
	if !strings.Contains(r.log.text(), "cache: down") {
		t.Errorf("cache failure not logged:\n%s", r.log.text())
	}
}

func TestFaultScreenEndsWhenCancelled(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.Wait(t)
	r.cancel()
	<-r.done
}

func TestFaultScreenEndsWhenTheWindowCloses(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.Wait(t)
	r.screen.Close()
	<-r.done
}

func TestPanicBecomesAFaultScreenAndAShowFailureIsLogged(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{panicOnDashboard: true}, battery{}, snapshots{}, errDown)
	got := r.screen.Wait(t)
	if !strings.HasPrefix(got.Kind, "fault:"+InternalFault+":paint bug") {
		t.Errorf("frame %q", got.Kind)
	}
	r.cancel()
	<-r.done
	text := r.log.text()
	if !strings.Contains(text, "panic: paint bug") || !strings.Contains(text, "showing a frame: down") {
		t.Errorf("log:\n%s", text)
	}
}
