package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
)

// Landscape is the layout of the landscape drawing: 2160 by 1620, the weather in
// a left-hand column and the air quality, warning, headlines and footer in a
// right-hand one (FR-030). The current conditions are 360 high, their
// maximum, minimum and UV listed beside the temperature; the chart takes
// the height that frees (FR-010 amendment 3).
var Landscape = landscape()

func landscape() Geometry {
	g := Geometry{
		Geometry: screens.For(surface.Landscape, MenuButtons),
		Header:   rect(24, 24, 1276, 150),
		Current:  rect(24, 194, 1276, 360),
		Chart:    rect(24, 574, 1276, 626),
		Forecast: rect(24, 1220, 1276, 376),
		Air:      rect(1324, 24, 812, 360),
		Warning:  rect(1324, 404, 812, 110),
		News:     rect(1324, 534, 812, 920),
		Footer:   rect(1324, 1474, 812, 122),
		AirSpots: AirSpots{Face: image.Pt(156, 146), BandY: 326, Cols: [2]int{436, 666}, Rows: [2]int{116, 266}},

		NewsColumns: 1,
	}
	g.finish()
	return g
}
