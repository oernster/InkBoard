// Package theme is the only home for colours (invariant I-4). The hues are
// the colour probe's pure ones, which the panel showed vivid and distinct;
// LAYOUT-MOCKUP.svg's darker shades read as grey on it (NFR-COLOUR-002).
// Colour carries meaning here while black carries every reading.
package theme

import (
	"image/color"

	"inkboard/internal/domain"

	shared "remarkablepro-common/ui/theme"
)

// Black, white and red are the shared screens' (remarkablepro-common's
// theme); the rest are the dashboard's own.
var (
	Black  = shared.Black
	White  = shared.White
	Red    = shared.Red
	Cloud  = color.RGBA{0xb8, 0xb8, 0xb8, 0xff}
	Yellow = color.RGBA{0xff, 0xff, 0x00, 0xff}
	Orange = color.RGBA{0xff, 0x80, 0x00, 0xff}
	Green  = color.RGBA{0x00, 0xff, 0x00, 0xff}
	Blue   = color.RGBA{0x00, 0x00, 0xff, 0xff}
	Cyan   = color.RGBA{0x00, 0xff, 0xff, 0xff}
	Purple = color.RGBA{0x80, 0x00, 0xff, 0xff}
	Sun    = Yellow
	Sunset = Orange
	Amber  = Orange
	Cold   = Blue
	Water  = Blue
	// RainBar is the outlook's rain bars, their scale and their key: the
	// pure blue, set against the line's purple (FR-013 amendment 4).
	RainBar   = Blue
	Snow      = Cyan
	Lightning = Yellow
)

// Roles: the day's high and low, an out-of-date "Updated" line, a low
// battery and a healthy one; the chart's temperature line, drawn in the
// same colour as its key so the key names it (FR-013 amendment 2).
var (
	Max        = Red
	Min        = Cold
	Stale      = Red
	BatteryLow = Red
	BatteryMid = Yellow
	BatteryOK  = Green

	TemperatureLine = Purple
)

// AirBand colours: good and fair a joyful yellow, chosen by the owner over
// the mock-up's green; moderate amber, poor and worse red (FR-016).
func AirBand(b domain.AirBand) color.RGBA {
	switch {
	case b <= domain.AirFair:
		return Yellow
	case b == domain.AirModerate:
		return Amber
	default:
		return Red
	}
}

// UVBand colours follow the WHO scheme: green, yellow, orange, red, purple.
func UVBand(b domain.UVBand) color.RGBA {
	return []color.RGBA{Green, Yellow, Amber, Red, Purple}[b]
}

// WindBand colours the wind arrow by strength (FR-007).
func WindBand(b domain.WindBand) color.RGBA {
	return []color.RGBA{Green, Amber, Red, Purple}[b]
}

// Warning colours a warning strip by level (FR-017); an unknown level is grey.
func Warning(l domain.WarningLevel) color.RGBA {
	return []color.RGBA{Cloud, Yellow, Amber, Red}[l]
}
