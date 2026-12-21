package paint

import (
	"image"

	"remarkablepro-common/application/story"
)

// StoryBackLabel is the wording of the button that leaves a story (FR-035).
const StoryBackLabel = "Back to the dashboard"

// StoryPages splits a story's text into the pages the story page shows.
func (p *Painter) StoryPages(v story.View) [][]string { return p.screens.StoryPages(v) }

// Story draws one page of a story (FR-034 to FR-036).
func (p *Painter) Story(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, StoryBackLabel)
}
