package app

import (
	"context"
	"image"
	"time"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
)

// StoryTimeout returns a story page left alone to the dashboard (FR-038).
const StoryTimeout = 10 * time.Minute

// headlineAt is the headline drawn where p was tapped, if any (FR-034).
func headlineAt(v application.DashboardView, p image.Point) (domain.Headline, bool) {
	hs := v.News.Headlines
	if !v.News.HasData {
		return domain.Headline{}, false
	}
	for i, block := range layout.HeadlineBlocks(layout.NewsPanel(len(v.Warnings) > 0), len(hs)) {
		if p.In(block) {
			return hs[i], true
		}
	}
	return domain.Headline{}, false
}

// story shows a headline's story until Back, the timeout, the window closing
// or ctx ending (FR-034 to FR-038). Refreshes due meanwhile still run through
// refresh, which answers the wait for the next one; story answers how it
// ended and the wait then due.
func (a *App) story(ctx context.Context, s domain.Settings, h domain.Headline,
	next <-chan time.Time, refresh func() <-chan time.Time) (choice, <-chan time.Time) {
	v := application.StoryWaiting(s, h)
	page, pages := 0, 1
	draw := func() {
		a.guard(s.Rotation, func() {
			pages = len(a.d.Painter.StoryPages(v))
			a.show(a.d.Painter.Story(v, page), s.Rotation)
		})
	}
	draw()
	full, err := application.ComposeStory(ctx, a.d.Articles, s, h)
	if err != nil {
		a.d.Log.Printf("%v", err)
	}
	v = full
	draw()
	timeout := a.d.After(StoryTimeout)
	for {
		select {
		case <-ctx.Done():
			return choiceGone, next
		case <-a.d.Screen.Closed():
			return choiceGone, next
		case <-timeout:
			return choiceBack, next
		case <-next:
			next = refresh()
		case p := <-a.d.Screen.Taps():
			switch {
			case p.In(layout.StoryBack):
				return choiceBack, next
			case p.In(layout.StoryPrev) && page > 0:
				page--
			case p.In(layout.StoryNext) && page < pages-1:
				page++
			default:
				continue
			}
			draw()
			timeout = a.d.After(StoryTimeout)
		}
	}
}
