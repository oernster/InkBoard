package paint

import (
	"os"
	"remarkablepro-common/testkit"
	"testing"
	"time"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/domain/surface"
)

// The portrait goldens (FR-044), each inspected by eye against
// PORTRAIT-MOCKUP.svg before it was accepted.

func TestPortraitDashboardMatchesGolden(t *testing.T) {
	p := painterIn(t, layout.Portrait)
	eight := application.ComposeView(sampleSettings(), surface.Portrait, sampleSnapshot(domain.MaxHeadlines, false), domain.Battery{Percent: 97, Charging: true}, nil, sampleAt)
	testkit.Golden(t, "portrait-dashboard", p.Dashboard(eight))

	warned := application.ComposeView(sampleSettings(), surface.Portrait, sampleSnapshot(domain.MaxHeadlines, true), domain.Battery{Percent: 12}, nil, sampleAt.Add(2*time.Hour))
	testkit.Golden(t, "portrait-dashboard-warning", p.Dashboard(warned))

	empty := application.ComposeView(sampleSettings(), surface.Portrait, domain.Snapshot{}, domain.Battery{}, os.ErrNotExist, sampleAt)
	testkit.Golden(t, "portrait-dashboard-empty", p.Dashboard(empty))
}

func TestPortraitScreensMatchGoldens(t *testing.T) {
	p := painterIn(t, layout.Portrait)
	testkit.Golden(t, "portrait-fault", p.Fault("Settings need attention", "settings file /home/root/.config/example/settings.json: invalid setting headlineCount: 99 is outside 5 to 8"))
	testkit.Golden(t, "portrait-menu", p.Menu())
	categories := []string{catalogue.OwnFeeds, "Top stories", "UK", "World", "Technology", "Science", "Sport", "Business"}
	testkit.Golden(t, "portrait-choices", p.Choices(catalogue.Title, categories, 5))
	long := sampleStory(12)
	testkit.Golden(t, "portrait-story-first", p.Story(long, 0))
	testkit.Golden(t, "portrait-story-last", p.Story(long, p.StoryPages(long)-1))
}
