package paint

import (
	"image"
	"slices"

	"inkboard/internal/ui/layout"
	"remarkablepro-common/ui/screens"
)

// Wording of the menu's own buttons; About and Licence take the shared
// wording.
const (
	MenuFeedsLabel = "Change news feed"
	MenuUnitsLabel = "Change units"
	MenuBackLabel  = screens.BackLabel
)

// menuButtons are the menu's buttons in their places; Close is named by
// menuLabels.
var menuButtons = []string{
	layout.MenuFeeds: MenuFeedsLabel, layout.MenuUnits: MenuUnitsLabel, layout.MenuAbout: screens.AboutLabel, layout.MenuLicence: screens.LicenceLabel,
	layout.MenuBack: MenuBackLabel,
}

// menuLabels are the menu's buttons in their places, Close naming the app.
func (p *Painter) menuLabels() []string {
	labels := slices.Clone(menuButtons)
	labels[layout.MenuClose] = screens.CloseLabel(p.about.Title)
	return labels
}

// menuButton draws the corner control that opens the menu.
func (c frame) menuButton() { screens.MenuControl(c.Canvas, c.p.g.MenuControl) }

// Menu draws the menu screen: change the news feed, change the units, About, Licence, close
// the app or go back, each a button far larger than a fingertip.
func (p *Painter) Menu() *image.RGBA { return p.screens.Menu(p.menuLabels()) }

// About draws the About screen (FR-033 amendment 5).
func (p *Painter) About(a screens.About) *image.RGBA { return p.screens.About(a) }

// Choices draws a choice screen (FR-040): the title, a button per label (the
// one at marked with a heavier border; none when marked is out of range),
// then Back.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}
