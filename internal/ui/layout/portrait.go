package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
)

// Portrait is the layout of the portrait drawing: 1620 by 2160, the panels
// stacked full width with the air quality beside the forecast, then the
// chart across the whole width so its hours have room, then the
// headlines in two columns filling what is left (FR-044, FR-045,
// FR-044 amendment 1).
var Portrait = portrait()

func portrait() Geometry {
	g := Geometry{
		Geometry: screens.For(surface.Portrait, MenuButtons),
		Header:   rect(24, 24, 1572, 150),
		Current:  rect(24, 194, 1572, 360),
		Forecast: rect(24, 574, 960, 360),
		Air:      rect(1004, 574, 592, 360),
		Chart:    rect(24, 954, 1572, 396),
		Warning:  rect(24, 1370, 1572, 110),
		News:     rect(24, 1500, 1572, 494),
		Footer:   rect(24, 2014, 1572, 122),
		AirSpots: AirSpots{Face: image.Pt(150, 146), BandY: 326, Cols: [2]int{350, 510}, Rows: [2]int{116, 266}},

		NewsColumns:   2,
		HeadlineFloor: HeadlineFullBlock,
	}
	g.finish()
	return g
}
