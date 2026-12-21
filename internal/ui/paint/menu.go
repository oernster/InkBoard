package paint

import (
	"image"

	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
	"remarkablepro-display/internal/ui/theme"
)

// Wording of the menu's buttons.
const (
	MenuTurnLabel  = "Turn the screen"
	MenuFeedsLabel = "Change news feed"
	MenuCloseLabel = "Close the dashboard"
	MenuBackLabel  = "Back"
)

// The menu button's drawing: three bars, centred in MenuControl.
const (
	menuBars      = 3
	menuBarW      = 64
	menuBarH      = 8
	menuBarStep   = 20
	menuTextDrop  = 28
	menuEdgeWidth = 6
	// inUseEdgeWidth marks the choice in use with a heavier border.
	inUseEdgeWidth = 16
	choiceTextDrop = 22
)

// menuButton draws the corner control that opens the menu.
func (c canvas) menuButton() {
	r := layout.MenuControl
	left := r.Min.X + (r.Dx()-menuBarW)/2
	top := r.Min.Y + (r.Dy()-((menuBars-1)*menuBarStep+menuBarH))/2
	for i := range menuBars {
		y := top + i*menuBarStep
		c.fill(image.Rect(left, y, left+menuBarW, y+menuBarH), theme.Black)
	}
}

// Menu draws the menu screen: turn the screen, change the news feed, close
// the dashboard or go back, each a button far larger than a fingertip.
func (p *Painter) Menu() *image.RGBA {
	c := p.newFrame()
	for _, b := range []struct {
		r     image.Rectangle
		label string
	}{
		{layout.MenuTurn, MenuTurnLabel}, {layout.MenuFeeds, MenuFeedsLabel},
		{layout.MenuClose, MenuCloseLabel}, {layout.MenuBack, MenuBackLabel},
	} {
		c.panel(b.r, layout.Radius, menuEdgeWidth, nil, theme.Black)
		c.text(b.label, b.r.Min.X+b.r.Dx()/2, b.r.Min.Y+b.r.Dy()/2+menuTextDrop, layout.MenuPx, true, theme.Black, Middle)
	}
	return c.img
}

// Choices draws a choice screen (FR-040): the title, a button per label (the
// one at marked with a heavier border; none when marked is out of range),
// then Back. A label too long for its button is cut with an ellipsis.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	c := p.newFrame()
	c.text(title, layout.Width/2, layout.ChoiceTitleY, layout.ChoiceTitlePx, true, theme.Black, Middle)
	buttons := layout.ChoiceButtons(len(labels))
	for i, b := range buttons {
		label, edge := MenuBackLabel, float64(menuEdgeWidth)
		if i < len(buttons)-1 {
			label = domain.FitWords(labels[i], c.fits(b.Dx()-2*layout.Pad, layout.ChoicePx, true))
			if i == marked {
				edge = inUseEdgeWidth
			}
		}
		c.panel(b, layout.Radius, edge, nil, theme.Black)
		c.text(label, b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2+choiceTextDrop, layout.ChoicePx, true, theme.Black, Middle)
	}
	return c.img
}
