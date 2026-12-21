// Package app is the dashboard's run loop: it shows the cached data at once,
// refreshes on the interval, opens a headline's story when it is tapped,
// offers a menu to change the feed or close it, redraws whatever is showing
// in the other layout when the tablet is turned (FR-043) and never lets a
// failure leave a blank or frozen screen without saying why.
package app

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
)

// Screen is where frames go and where taps and turns come from (qtfb on the
// tablet). Each frame shown is drawn in the layout Layout gives; Turns
// signals that the layout may have changed, so what is showing is drawn
// again.
type Screen interface {
	Show(frame *image.RGBA) error
	Layout() domain.Layout
	Turns() <-chan struct{}
	Taps() <-chan image.Point
	Closed() <-chan struct{}
}

// Painter turns a view into a frame in one layout. Geometry is that layout,
// which taps on its frames are read against.
type Painter interface {
	Geometry() layout.Geometry
	Dashboard(v application.DashboardView) *image.RGBA
	Fault(title, detail string) *image.RGBA
	Menu() *image.RGBA
	Story(v application.StoryView, page int) *image.RGBA
	StoryPages(v application.StoryView) [][]string
	Choices(title string, labels []string, marked int) *image.RGBA
}

// Painters holds a painter for each layout.
type Painters struct{ Landscape, Portrait Painter }

// For is the painter for layout l.
func (p Painters) For(l domain.Layout) Painter {
	if l == domain.LayoutPortrait {
		return p.Portrait
	}
	return p.Landscape
}

// Wording of the two fault screens.
const (
	SettingsFault = "Settings need attention"
	InternalFault = "The dashboard hit a problem"
)

// MenuMargin widens the menu button's tap target beyond its drawing, since a
// finger is wider than the bars.
const MenuMargin = 24

// MenuTimeout closes a menu left open, so a tablet on a shelf goes back to
// the dashboard on its own.
const MenuTimeout = time.Minute

// choice is what the menu ended with.
type choice int

const (
	choiceBack choice = iota
	choiceClose
	choiceFeeds
	choiceGone // the window closed or the run was cancelled
)

// Deps are the collaborators the composition root hands over.
type Deps struct {
	Settings  application.SettingsStore
	Snapshots application.SnapshotStore
	Battery   application.BatteryReader
	Refresher application.Refresher
	Articles  application.ArticleSource
	// Catalogue is the built-in list of feeds by category (FR-042).
	Catalogue []domain.Category
	Clock     application.Clock
	Log       application.Logger
	Painters  Painters
	Screen    Screen
	// After waits for the next refresh; time.After in production.
	After func(time.Duration) <-chan time.Time
}

// App runs one session of the dashboard. view is the dashboard last drawn,
// which a tap on a headline is read against.
type App struct {
	d    Deps
	view application.DashboardView
}

// New builds the run loop.
func New(d Deps) *App { return &App{d: d} }

// painter is the painter for the layout the screen is in now.
func (a *App) painter() Painter { return a.d.Painters.For(a.d.Screen.Layout()) }

func (a *App) menuHit(p image.Point) bool {
	return p.In(a.painter().Geometry().MenuControl.Inset(-MenuMargin))
}

// menu shows the menu and waits for a choice. A tap outside the buttons is
// ignored; a minute without a choice counts as Back.
func (a *App) menu(ctx context.Context) choice {
	draw := func() { a.guard(func() { a.show(a.painter().Menu()) }) }
	draw()
	timeout := a.d.After(MenuTimeout)
	for {
		select {
		case <-ctx.Done():
			return choiceGone
		case <-a.d.Screen.Closed():
			return choiceGone
		case <-timeout:
			return choiceBack
		case <-a.d.Screen.Turns():
			draw()
		case p := <-a.d.Screen.Taps():
			g := a.painter().Geometry()
			switch {
			case p.In(g.MenuFeeds):
				return choiceFeeds
			case p.In(g.MenuClose):
				a.d.Log.Printf("closed from the menu")
				return choiceClose
			case p.In(g.MenuBack):
				return choiceBack
			}
		}
	}
}

// Run shows the dashboard until ctx ends or the window closes.
func (a *App) Run(ctx context.Context) {
	s, err := a.d.Settings.Load()
	if err != nil {
		a.d.Log.Printf("settings: %v", err)
		a.faulted(ctx, err.Error())
		return
	}
	snap, err := a.d.Snapshots.Load()
	if err != nil {
		a.d.Log.Printf("cache: %v", err)
	}
	a.draw(s, snap)
	refresh := func() <-chan time.Time {
		a.guard(func() { snap = a.d.Refresher.Refresh(ctx, s, snap) })
		return a.d.After(s.RefreshInterval)
	}
	next := a.d.After(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-a.d.Screen.Turns():
			a.draw(s, snap)
		case <-next:
			next = refresh()
			a.draw(s, snap)
		case p := <-a.d.Screen.Taps():
			if h, ok := headlineAt(a.painter().Geometry(), a.view, p); ok {
				var how choice
				if how, next = a.story(ctx, s, h, next, refresh); how == choiceGone {
					return
				}
				a.draw(s, snap)
				continue
			}
			if !a.menuHit(p) {
				continue
			}
			switch a.menu(ctx) {
			case choiceGone, choiceClose:
				return
			case choiceFeeds:
				feed, picked, gone := a.pickFeed(ctx, s)
				if gone {
					return
				}
				if picked {
					var err error
					if s, snap, err = application.ChooseFeed(a.d.Settings, s, snap, feed); err != nil {
						a.d.Log.Printf("%v", err)
					}
					a.d.Log.Printf("news feed now %q", feed.Name)
					next = a.d.After(0)
				}
			}
			a.draw(s, snap)
		}
	}
}

// faulted shows why the dashboard cannot start until ctx ends, the window
// closes or the menu closes it.
func (a *App) faulted(ctx context.Context, detail string) {
	draw := func() { a.show(a.painter().Fault(SettingsFault, detail)) }
	draw()
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-a.d.Screen.Turns():
			draw()
		case p := <-a.d.Screen.Taps():
			if !a.menuHit(p) {
				continue
			}
			switch a.menu(ctx) {
			case choiceGone, choiceClose:
				return
			case choiceFeeds:
				// With no settings there is no feed list to show.
			}
			draw()
		}
	}
}

// draw composes and shows the dashboard in the layout the screen is in.
func (a *App) draw(s domain.Settings, snap domain.Snapshot) {
	a.guard(func() {
		b, err := a.d.Battery.Battery()
		if err != nil {
			a.d.Log.Printf("battery: %v", err)
		}
		l := a.d.Screen.Layout()
		a.view = application.ComposeView(s, l, snap, b, err, a.d.Clock.Now())
		a.show(a.d.Painters.For(l).Dashboard(a.view))
	})
}

// guard runs work, turning a panic into a log line and a fault screen.
func (a *App) guard(work func()) {
	defer func() {
		if p := recover(); p != nil {
			a.d.Log.Printf("panic: %v", p)
			a.show(a.painter().Fault(InternalFault, fmt.Sprint(p)))
		}
	}()
	work()
}

func (a *App) show(frame *image.RGBA) {
	if err := a.d.Screen.Show(frame); err != nil {
		a.d.Log.Printf("showing a frame: %v", err)
	}
}
