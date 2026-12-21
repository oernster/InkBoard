package paint

import (
	"image"

	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/screens"
)

// StoryBackLabel is the wording of the button that leaves a story (FR-035).
const StoryBackLabel = "Back to the dashboard"

// StoryPages is how many pages the story takes in this painter's layout.
func (p *Painter) StoryPages(v story.View) int { return p.screens.StoryPages(v) }

// Story draws one page of a story (FR-034 to FR-036).
func (p *Painter) Story(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, StoryBackLabel)
}

// Licence draws a page of the licence, whose Back goes back to the menu
// (FR-033 amendment 5).
func (p *Painter) Licence(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, screens.BackLabel)
}
