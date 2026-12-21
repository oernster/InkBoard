package app

import (
	"context"

	"remarkablepro-display/internal/domain"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/domain/news"

	"remarkablepro-common/ui/screens"
)

// pickFeed lets the owner choose a feed by category (FR-040): the categories
// first, then the feeds of the one tapped. Back on a feed list returns to the
// categories; Back on the categories answers picked false, as does a minute
// without a choice on either. gone is true when the window closed or the run ended.
func (a *App) pickFeed(ctx context.Context, s domain.Settings) (feed news.Feed, picked, gone bool) {
	categories := catalogue.Categories(s.Feeds, a.d.Catalogue)
	for {
		i := a.session().Choose(ctx, catalogue.Title, catalogue.CategoryNames(categories), catalogue.CategoryIndex(categories, s.Feed))
		if i < 0 {
			return news.Feed{}, false, i == screens.Gone
		}
		c := categories[i]
		j := a.session().Choose(ctx, c.Name, catalogue.FeedNames(c.Feeds), catalogue.FeedIndex(c.Feeds, s.Feed))
		switch {
		case j >= 0:
			return c.Feeds[j], true, false
		case j != screens.Back:
			return news.Feed{}, false, j == screens.Gone
		}
	}
}
