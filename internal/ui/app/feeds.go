package app

import (
	"context"
	"image"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
)

// What a choice screen answered besides the index tapped: Back; nothing
// because the minute ran out; nothing because the window went.
const (
	choseBack    = -1
	choseTimeout = -2
	choseGone    = -3
)

// pickFeed lets the owner choose a feed by category (FR-040): the categories
// first, then the feeds of the one tapped. Back on a feed list returns to the
// categories; Back on the categories answers picked false, as does a minute
// without a choice on either. gone is true when the window closed or the run ended.
func (a *App) pickFeed(ctx context.Context, s domain.Settings) (feed domain.Feed, picked, gone bool) {
	categories := application.FeedCategories(s, a.d.Catalogue)
	for {
		i := a.choose(ctx, application.CategoriesTitle, application.CategoryNames(categories), application.CategoryIndex(categories, s.Feed))
		if i < 0 {
			return domain.Feed{}, false, i == choseGone
		}
		c := categories[i]
		j := a.choose(ctx, c.Name, application.FeedNames(c.Feeds), application.FeedIndex(c.Feeds, s.Feed))
		switch {
		case j >= 0:
			return c.Feeds[j], true, false
		case j != choseBack:
			return domain.Feed{}, false, j == choseGone
		}
	}
}

// choose shows one choice screen and answers the index tapped, else one of
// the chose constants. A tap on no button is ignored; a turn draws the screen
// again in the other layout.
func (a *App) choose(ctx context.Context, title string, labels []string, marked int) int {
	draw := func() { a.guard(func() { a.show(a.painter().Choices(title, labels, marked)) }) }
	draw()
	timeout := a.d.After(MenuTimeout)
	for {
		select {
		case <-ctx.Done():
			return choseGone
		case <-a.d.Screen.Closed():
			return choseGone
		case <-timeout:
			return choseTimeout
		case <-a.d.Screen.Turns():
			draw()
		case p := <-a.d.Screen.Taps():
			buttons := a.painter().Geometry().ChoiceButtons(len(labels))
			if i := tapped(buttons, p); i >= 0 {
				if i == len(buttons)-1 {
					return choseBack
				}
				return i
			}
		}
	}
}

// tapped is the index of the button holding p; -1 when none does.
func tapped(buttons []image.Rectangle, p image.Point) int {
	for i, b := range buttons {
		if p.In(b) {
			return i
		}
	}
	return -1
}
