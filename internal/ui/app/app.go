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

	"inkboard/internal/application"
	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"

	"remarkablepro-common/ui/screens"
)

// Screen is where frames go and where taps and turns come from: the shared
// screens' Screen.
type Screen = screens.Screen

// Painter turns a view into a frame in one layout. Geometry is that layout,
// which taps on its frames are read against; the menu, choice and story
// screens are drawn as the shared screens' Drawer.
type Painter interface {
	screens.Drawer
	Geometry() layout.Geometry
	Dashboard(v application.DashboardView) *image.RGBA
	Fault(title, detail string) *image.RGBA
}

// Painters holds a painter for each layout.
type Painters struct{ Landscape, Portrait Painter }

// For is the painter for layout l.
func (p Painters) For(l surface.Layout) Painter {
	if l == surface.Portrait {
		return p.Portrait
	}
	return p.Landscape
}

// Wording of the two fault screens.
const (
	SettingsFault = "Settings need attention"
	InternalFault = "The dashboard hit a problem"
)

// choice is what the menu ended with.
type choice int

const (
	choiceBack choice = iota
	choiceClose
	choiceFeeds
	choiceUnits
	choiceGone // the window closed or the run was cancelled
)

// Deps are the collaborators the composition root hands over.
type Deps struct {
	Settings  application.SettingsStore
	Snapshots application.SnapshotStore
	Battery   application.BatteryReader
	Refresher application.Refresher
	Articles  story.Source
	Pictures  story.Pictures
	// Catalogue is the built-in list of feeds by category (FR-042).
	Catalogue []news.Category
	Clock     application.Clock
	Log       logging.Logger
	Painters  Painters
	Screen    Screen
	// After waits, waking a tablet that sleeps; awake.Keeper's After in
	// production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	// Info is what the menu's About and Licence show (FR-033 amendment 5).
	Info screens.Info
}

// App runs one session of the dashboard. view is the dashboard last drawn,
// which a tap on a headline is read against.
type App struct {
	d     Deps
	view  application.DashboardView
	shown screens.Showing
}

// New builds the run loop.
func New(d Deps) *App { return &App{d: d} }

// painter is the painter for the layout the screen is in now.
func (a *App) painter() Painter { return a.d.Painters.For(a.d.Screen.Layout()) }

func (a *App) menuHit(p image.Point) bool {
	g := a.painter().Geometry()
	return screens.MenuHit(g.MenuControl, g.Panels(p))
}

// session runs the shared menu, choice and story screens on this app's
// screen, drawn by the painter for the layout the screen is in.
func (a *App) session() screens.Session {
	return screens.Session{
		Screen: a.d.Screen, Drawer: func() screens.Drawer { return a.painter() },
		After: a.d.After, Guard: a.guard, Log: a.d.Log,
	}
}

// menu shows the menu over the page that draw shows and waits for a choice; a minute without one counts as
// Back. About and Licence come back to it (FR-033 amendment 5); refreshes due
// meanwhile run through refresh; menu answers the wait then due.
func (a *App) menu(ctx context.Context, draw func(), next <-chan time.Time, refresh func() <-chan time.Time) (choice, <-chan time.Time) {
	c, next := a.shown.Over(draw)(a.session()).MenuWith(ctx, a.d.Info, layout.MenuAbout, layout.MenuLicence, next, refresh)
	return a.choiceOf(c), next
}

// choiceOf is what the menu's answer c asks of the dashboard.
func (a *App) choiceOf(c int) choice {
	switch c {
	case screens.Gone:
		return choiceGone
	case layout.MenuFeeds:
		return choiceFeeds
	case layout.MenuUnits:
		return choiceUnits
	case layout.MenuClose:
		a.d.Log.Printf("closed from the menu")
		return choiceClose
	}
	return choiceBack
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
		defer a.d.Awake()()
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
			var c choice
			c, next = a.menu(ctx, func() { a.draw(s, snap) }, next, refresh)
			switch c {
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
			case choiceUnits:
				var gone bool
				if s, gone = a.pickUnits(ctx, s); gone {
					return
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
			switch c, _ := a.menu(ctx, draw, nil, nil); c {
			case choiceGone, choiceClose:
				return
			case choiceFeeds, choiceUnits:
				// With no settings there is no feed list to show nor
				// settings file to record units in.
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

func (a *App) show(frame *image.RGBA) { a.shown.Show(a.session(), frame) }
