package paint

import (
	"image"

	"remarkablepro-common/ui/screens"
)

// Wording of the menu's buttons, in the order of layout.MenuFeeds,
// layout.MenuClose and layout.MenuBack.
const (
	MenuFeedsLabel = "Change news feed"
	MenuCloseLabel = "Close the dashboard"
	MenuBackLabel  = screens.BackLabel
)

var menuLabels = []string{MenuFeedsLabel, MenuCloseLabel, MenuBackLabel}

// menuButton draws the corner control that opens the menu.
func (c frame) menuButton() { screens.MenuControl(c.Canvas, c.p.g.MenuControl) }

// Menu draws the menu screen: change the news feed, close the dashboard or go
// back, each a button far larger than a fingertip.
func (p *Painter) Menu() *image.RGBA { return p.screens.Menu(menuLabels) }

// Choices draws a choice screen (FR-040): the title, a button per label (the
// one at marked with a heavier border; none when marked is out of range),
// then Back.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}
