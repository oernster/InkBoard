package application

import (
	"slices"
	"testing"

	"remarkablepro-display/internal/domain"
)

var sampleCatalogue = []domain.Category{
	{Name: "Science", Feeds: []domain.Feed{otherFeed}},
	{Name: "Sport", Feeds: []domain.Feed{{Name: "Sample Sport", URL: "https://example.com/sport"}}},
}

func TestFeedCategoriesPutTheOwnersFeedsFirst(t *testing.T) {
	t.Parallel()
	s := testSettings()
	if got := CategoryNames(FeedCategories(s, sampleCatalogue)); !slices.Equal(got, []string{"Science", "Sport"}) {
		t.Errorf("no own feeds gave %v", got)
	}
	s.Feeds = []domain.Feed{s.Feed}
	got := FeedCategories(s, sampleCatalogue)
	if names := CategoryNames(got); !slices.Equal(names, []string{OwnFeeds, "Science", "Sport"}) {
		t.Errorf("own feeds gave %v", names)
	}
	if len(sampleCatalogue) != 2 || sampleCatalogue[0].Name != "Science" {
		t.Error("the catalogue was changed")
	}
	if !slices.Equal(FeedNames(got[0].Feeds), []string{"Sample News"}) {
		t.Errorf("My feeds holds %v", FeedNames(got[0].Feeds))
	}
}

func TestTheFeedInUseIsFoundWhereItIs(t *testing.T) {
	t.Parallel()
	if i := CategoryIndex(sampleCatalogue, otherFeed); i != 0 {
		t.Errorf("category %d", i)
	}
	if i := CategoryIndex(sampleCatalogue, testSettings().Feed); i != -1 {
		t.Errorf("a feed in no category gave %d", i)
	}
	if i := FeedIndex(sampleCatalogue[1].Feeds, sampleCatalogue[1].Feeds[0]); i != 0 {
		t.Errorf("feed %d", i)
	}
}
