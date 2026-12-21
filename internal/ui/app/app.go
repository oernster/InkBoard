// Package app is the dashboard's run loop: it shows the cached data at once,
// refreshes on the interval, opens a headline's story when it is tapped,
// offers a menu to turn the screen or close it and never lets a failure leave a blank or frozen screen without saying why.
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

// Screen is where frames go and where taps come from (qtfb on the tablet).
type Screen interface {
	Show(frame *image.RGBA, r domain.Rotation) error
	Taps() <-chan image.Point
	Closed() <-chan struct{}
}

// Painter turns a view into a frame.
type Painter interface {
	Dashboard(v application.DashboardView) *image.RGBA
	Fault(title, detail string) *image.RGBA
	Menu() *image.RGBA
	Story(v application.StoryView, page int) *image.RGBA
	StoryPages(v application.StoryView) [][]string
	Choices(title string, labels []string, marked int) *image.RGBA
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
	choiceTurn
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
	Painter   Painter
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

func menuHit(p image.Point) bool { return p.In(layout.MenuControl.Inset(-MenuMargin)) }

// menu shows the menu and waits for a choice. A tap outside the three
// buttons is ignored; a minute without a choice counts as Back.
func (a *App) menu(ctx context.Context, r domain.Rotation) choice {
	a.guard(r, func() { a.show(a.d.Painter.Menu(), r) })
	timeout := a.d.After(MenuTimeout)
	for {
		select {
		case <-ctx.Done():
			return choiceGone
		case <-a.d.Screen.Closed():
			return choiceGone
		case <-timeout:
			return choiceBack
		case p := <-a.d.Screen.Taps():
			switch {
			case p.In(layout.MenuTurn):
				return choiceTurn
			case p.In(layout.MenuFeeds):
				return choiceFeeds
			case p.In(layout.MenuClose):
				a.d.Log.Printf("closed from the menu")
				return choiceClose
			case p.In(layout.MenuBack):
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
		a.guard(s.Rotation, func() { snap = a.d.Refresher.Refresh(ctx, s, snap) })
		return a.d.After(s.RefreshInterval)
	}
	next := a.d.After(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-next:
			next = refresh()
			a.draw(s, snap)
		case p := <-a.d.Screen.Taps():
			if h, ok := headlineAt(a.view, p); ok {
				var how choice
				if how, next = a.story(ctx, s, h, next, refresh); how == choiceGone {
					return
				}
				a.draw(s, snap)
				continue
			}
			if !menuHit(p) {
				continue
			}
			switch a.menu(ctx, s.Rotation) {
			case choiceGone, choiceClose:
				return
			case choiceTurn:
				flipped, err := application.Flip(a.d.Settings, s)
				if err != nil {
					a.d.Log.Printf("saving rotation: %v", err)
				}
				s = flipped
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
// closes or the menu closes it; the menu can also turn it so it can be read.
func (a *App) faulted(ctx context.Context, detail string) {
	r := domain.RotationUpright
	a.show(a.d.Painter.Fault(SettingsFault, detail), r)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case p := <-a.d.Screen.Taps():
			if !menuHit(p) {
				continue
			}
			switch a.menu(ctx, r) {
			case choiceGone, choiceClose:
				return
			case choiceTurn:
				r = r.Flipped()
			case choiceFeeds:
				// With no settings there is no feed list to show.
			}
			a.show(a.d.Painter.Fault(SettingsFault, detail), r)
		}
	}
}

// draw composes and shows the dashboard.
func (a *App) draw(s domain.Settings, snap domain.Snapshot) {
	a.guard(s.Rotation, func() {
		b, err := a.d.Battery.Battery()
		if err != nil {
			a.d.Log.Printf("battery: %v", err)
		}
		a.view = application.ComposeView(s, snap, b, err, a.d.Clock.Now())
		a.show(a.d.Painter.Dashboard(a.view), s.Rotation)
	})
}

// guard runs work, turning a panic into a log line and a fault screen.
func (a *App) guard(r domain.Rotation, work func()) {
	defer func() {
		if p := recover(); p != nil {
			a.d.Log.Printf("panic: %v", p)
			a.show(a.d.Painter.Fault(InternalFault, fmt.Sprint(p)), r)
		}
	}()
	work()
}

func (a *App) show(frame *image.RGBA, r domain.Rotation) {
	if err := a.d.Screen.Show(frame, r); err != nil {
		a.d.Log.Printf("showing a frame: %v", err)
	}
}
