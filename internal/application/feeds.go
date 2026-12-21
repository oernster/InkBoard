package application

import "remarkablepro-display/internal/domain"

// Wording of the feed choice (FR-040): the title over the categories and the
// category holding the owner's own feeds.
const (
	CategoriesTitle = "Choose a news feed"
	OwnFeeds        = "My feeds"
)

// FeedCategories are the categories to choose from (FR-040): the owner's own
// feeds first when there are any, then the catalogue (FR-042).
func FeedCategories(s domain.Settings, catalogue []domain.Category) []domain.Category {
	if len(s.Feeds) == 0 {
		return catalogue
	}
	return append([]domain.Category{{Name: OwnFeeds, Feeds: s.Feeds}}, catalogue...)
}

// CategoryNames are the categories' names, in order.
func CategoryNames(categories []domain.Category) []string {
	out := make([]string, len(categories))
	for i, c := range categories {
		out[i] = c.Name
	}
	return out
}

// FeedNames are the feeds' names, in order.
func FeedNames(feeds []domain.Feed) []string {
	out := make([]string, len(feeds))
	for i, f := range feeds {
		out[i] = f.Name
	}
	return out
}

// FeedIndex is where the feed in use stands in feeds; -1 when it is not
// there.
func FeedIndex(feeds []domain.Feed, inUse domain.Feed) int {
	for i, f := range feeds {
		if f == inUse {
			return i
		}
	}
	return -1
}

// CategoryIndex is the first category holding the feed in use; -1 when none
// does.
func CategoryIndex(categories []domain.Category, inUse domain.Feed) int {
	for i, c := range categories {
		if FeedIndex(c.Feeds, inUse) >= 0 {
			return i
		}
	}
	return -1
}
