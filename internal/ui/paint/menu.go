package paint

import (
	"image"

	"remarkablepro-common/ui/screens"
	"remarkablepro-display/internal/ui/layout"
)

// Wording of the menu's own buttons; About and Licence take the shared
// wording.
const (
	MenuFeedsLabel = "Change news feed"
	MenuCloseLabel = "Close the dashboard"
	MenuBackLabel  = screens.BackLabel
)

// menuLabels are the menu's buttons in their places.
var menuLabels = []string{
	layout.MenuFeeds: MenuFeedsLabel, layout.MenuAbout: screens.AboutLabel, layout.MenuLicence: screens.LicenceLabel,
	layout.MenuClose: MenuCloseLabel, layout.MenuBack: MenuBackLabel,
}

// menuButton draws the corner control that opens the menu.
func (c frame) menuButton() { screens.MenuControl(c.Canvas, c.p.g.MenuControl) }

// Menu draws the menu screen: change the news feed, About, Licence, close
// the dashboard or go back, each a button far larger than a fingertip.
func (p *Painter) Menu() *image.RGBA { return p.screens.Menu(menuLabels) }

// About draws the About screen (FR-033 amendment 5).
func (p *Painter) About(a screens.About) *image.RGBA { return p.screens.About(a) }

// Choices draws a choice screen (FR-040): the title, a button per label (the
// one at marked with a heavier border; none when marked is out of range),
// then Back.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}
