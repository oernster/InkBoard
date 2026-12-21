package feeds

import (
	"testing"

	"remarkablepro-display/internal/domain"
)

// "My feeds" takes one place on the category list ahead of the catalogue.
const ownCategory = 1

func TestCatalogueFitsTheScreensAndEveryFeedIsUsable(t *testing.T) {
	t.Parallel()
	if len(Catalogue)+ownCategory > domain.MaxChoices {
		t.Fatalf("%d categories and My feeds do not fit a list of %d", len(Catalogue), domain.MaxChoices)
	}
	names := map[string]bool{}
	for _, c := range Catalogue {
		if c.Name == "" || names[c.Name] {
			t.Errorf("category %q is unnamed or repeated", c.Name)
		}
		names[c.Name] = true
		if err := domain.CheckFeeds(c.Feeds, 1); err != nil {
			t.Errorf("%s: %v", c.Name, err)
		}
	}
	if DefaultFeed.URL != BBCTopStoriesURL {
		t.Errorf("the default feed is %+v", DefaultFeed)
	}
}
