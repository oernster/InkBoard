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

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
)

var (
	errDown = errors.New("down")
	menuTap = image.Pt(layout.MenuControl.Min.X+1, layout.MenuControl.Min.Y+1)
	now     = time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
)

type shown struct {
	kind     string
	rotation domain.Rotation
}

// fakeScreen records frames; the test drives taps and closing.
type fakeScreen struct {
	mu      sync.Mutex
	frames  []shown
	taps    chan image.Point
	closed  chan struct{}
	showErr error
	notify  chan struct{}
	// read counts the frames wait has handed back, so each wait answers the
	// next frame shown rather than the latest.
	read int
}

func newScreen() *fakeScreen {
	return &fakeScreen{taps: make(chan image.Point), closed: make(chan struct{}), notify: make(chan struct{}, 64)}
}

func (f *fakeScreen) Show(img *image.RGBA, r domain.Rotation) error {
	f.mu.Lock()
	f.frames = append(f.frames, shown{kind: string(img.Pix), rotation: r})
	f.mu.Unlock()
	f.notify <- struct{}{}
	return f.showErr
}
func (f *fakeScreen) Taps() <-chan image.Point { return f.taps }
func (f *fakeScreen) Closed() <-chan struct{}  { return f.closed }

func (f *fakeScreen) wait(t *testing.T) shown {
	t.Helper()
	select {
	case <-f.notify:
	case <-time.After(5 * time.Second):
		t.Fatal("no frame shown")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	got := f.frames[f.read]
	f.read++
	return got
}

// fakePainter labels frames by writing their kind into the pixels.
type fakePainter struct{ panicOnDashboard bool }

func frame(kind string) *image.RGBA { return &image.RGBA{Pix: []byte(kind)} }

func (p fakePainter) Dashboard(v application.DashboardView) *image.RGBA {
	if p.panicOnDashboard {
		panic("paint bug")
	}
	return frame("dashboard:" + v.Updated)
}
func (fakePainter) Fault(title, detail string) *image.RGBA {
	return frame("fault:" + title + ":" + detail)
}
func (fakePainter) Menu() *image.RGBA { return frame(menuFrame) }

// Story frames read "story:<title>:<page>:<note>"; each paragraph is a page.
func (fakePainter) Story(v application.StoryView, page int) *image.RGBA {
	return frame(fmt.Sprintf("story:%s:%d:%s", v.Title, page, v.Note))
}

// Choice screen frames read "choices:<title>:<marked>".
func (fakePainter) Choices(title string, _ []string, marked int) *image.RGBA {
	return frame(fmt.Sprintf("choices:%s:%d", title, marked))
}
func (fakePainter) StoryPages(v application.StoryView) [][]string {
	pages := make([][]string, max(len(v.Paragraphs), 1))
	return pages
}

const menuFrame = "menu"

// centre is a tap in the middle of a button.
func centre(r image.Rectangle) image.Point { return image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2) }

type settingsStore struct {
	s       domain.Settings
	err     error
	saved   domain.Rotation
	saves   int
	saveErr error
	feed    domain.Feed
}

func (f *settingsStore) SaveFeed(feed domain.Feed) error {
	f.feed = feed
	f.saves++
	return f.saveErr
}

func (f *settingsStore) Load() (domain.Settings, error) { return f.s, f.err }
func (f *settingsStore) SaveRotation(r domain.Rotation) error {
	f.saved = r
	f.saves++
	return f.saveErr
}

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

type news struct{}

func (news) Headlines(context.Context, string) ([]domain.Headline, error) { return nil, errDown }

type weather struct{}

func (weather) Weather(context.Context, domain.Settings) (domain.Weather, error) {
	return domain.Weather{}, nil
}

type air struct{}

func (air) Air(context.Context, domain.Settings) (domain.AirQuality, error) {
	return domain.AirQuality{}, errDown
}

type warnings struct{}

func (warnings) Warnings(context.Context, string) ([]domain.Warning, error) { return nil, errDown }

func validSettings() domain.Settings {
	return domain.Settings{Latitude: 1, Longitude: 1, PlaceName: "Sample Town", Zone: time.UTC, WarningRegion: "se",
		HeadlineCount: 5, RefreshInterval: 15 * time.Minute, LowBatteryPercent: 20, Rotation: domain.RotationUpright,
		Feed: domain.Feed{Name: "Sample News", URL: "https://example.com/1"}}
}

type rig struct {
	screen   *fakeScreen
	settings *settingsStore
	log      *log
	ticks    chan time.Time
	waits    chan time.Duration
	done     chan struct{}
	cancel   context.CancelFunc
}

// start runs the app against fakes; each option may change the collaborators
// before the run begins.
func start(t *testing.T, st *settingsStore, p Painter, bat battery, snap snapshots, showErr error, options ...func(*Deps)) *rig {
	t.Helper()
	r := &rig{screen: newScreen(), settings: st, log: &log{}, ticks: make(chan time.Time), waits: make(chan time.Duration, 8), done: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.screen.showErr = showErr
	refresher := application.NewRefresher(application.Sources{Weather: weather{}, Air: air{}, Warnings: warnings{}, News: news{}}, snap, clock{}, r.log)
	d := Deps{Settings: st, Snapshots: snap, Battery: bat, Refresher: refresher, Clock: clock{}, Log: r.log,
		Painter: p, Screen: r.screen, After: func(d time.Duration) <-chan time.Time { r.waits <- d; return r.ticks }}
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
	if got := r.screen.wait(t); got.kind != "dashboard:"+application.NotUpdated {
		t.Errorf("first frame %q", got.kind)
	}
	if d := <-r.waits; d != 0 {
		t.Errorf("first refresh waits %v, want at once", d)
	}
	r.ticks <- now
	if got := r.screen.wait(t); got.kind != "dashboard:Updated 09:00" {
		t.Errorf("refreshed frame %q", got.kind)
	}
	if d := <-r.waits; d != validSettings().RefreshInterval {
		t.Errorf("next refresh waits %v", d)
	}
	close(r.screen.closed)
	<-r.done
	if !strings.Contains(r.log.text(), "cache: down") {
		t.Errorf("cache failure not logged:\n%s", r.log.text())
	}
}

func TestFaultScreenEndsWhenCancelled(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.wait(t)
	r.cancel()
	<-r.done
}

func TestFaultScreenEndsWhenTheWindowCloses(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{err: errDown}, fakePainter{}, battery{}, snapshots{}, nil)
	r.screen.wait(t)
	close(r.screen.closed)
	<-r.done
}

func TestPanicBecomesAFaultScreenAndAShowFailureIsLogged(t *testing.T) {
	t.Parallel()
	r := start(t, &settingsStore{s: validSettings()}, fakePainter{panicOnDashboard: true}, battery{}, snapshots{}, errDown)
	got := r.screen.wait(t)
	if !strings.HasPrefix(got.kind, "fault:"+InternalFault+":paint bug") {
		t.Errorf("frame %q", got.kind)
	}
	r.cancel()
	<-r.done
	text := r.log.text()
	if !strings.Contains(text, "panic: paint bug") || !strings.Contains(text, "showing a frame: down") {
		t.Errorf("log:\n%s", text)
	}
}
