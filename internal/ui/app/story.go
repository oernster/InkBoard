package app

import (
	"context"
	"image"
	"time"

	"inkboard/internal/application"
	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"
)

// headlineAt is the headline drawn where p was tapped, if any (FR-034).
func headlineAt(g layout.Geometry, v application.DashboardView, p image.Point) (news.Headline, bool) {
	hs := v.News.Headlines
	if !v.News.HasData {
		return news.Headline{}, false
	}
	at := g.Panels(p)
	for i, block := range g.HeadlineBlocks(g.NewsPanel(len(v.Warnings) > 0), len(hs)) {
		if at.In(block) {
			return hs[i], true
		}
	}
	return news.Headline{}, false
}

// story shows a headline's story until Back, the timeout, the window closing
// or ctx ending (FR-034 to FR-038): its summary at once, then its full text.
// Refreshes due meanwhile still run through refresh; story answers how it
// ended and the wait then due.
func (a *App) story(ctx context.Context, s domain.Settings, h news.Headline,
	next <-chan time.Time, refresh func() <-chan time.Time) (choice, <-chan time.Time) {
	full := func() story.View {
		defer a.d.Awake()()
		v, err := story.Compose(ctx, a.d.Articles, a.d.Pictures, s.Local, h)
		if err != nil {
			a.d.Log.Printf("%v", err)
		}
		return v
	}
	gone, next := a.session().Story(ctx, story.Waiting(s.Local, h), full, next, refresh)
	if gone {
		return choiceGone, next
	}
	return choiceBack, next
}
