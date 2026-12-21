package theme

import (
	"image/color"
	"testing"

	"remarkablepro-display/internal/domain"
)

// TestEveryHueIsAProbeHue holds NFR-COLOUR-002: each colour the theme
// offers is one of the probe's pure hues, a grey or the chart's rain bars.
func TestEveryHueIsAProbeHue(t *testing.T) {
	probe := map[color.RGBA]bool{}
	for _, v := range []uint32{0xff0000, 0xff8000, 0xffff00, 0x00ff00, 0x00ffff, 0x0000ff, 0x8000ff} {
		probe[color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}] = true
	}
	offered := map[string]color.RGBA{
		"Red": Red, "Sun": Sun, "Sunset": Sunset, "Green": Green, "Amber": Amber, "Purple": Purple,
		"Cold": Cold, "Water": Water, "Yellow": Yellow, "Snow": Snow, "Lightning": Lightning,
		"Orange": Orange, "Blue": Blue, "Cyan": Cyan,
	}
	for name, c := range offered {
		if !probe[c] {
			t.Errorf("%s is %v, not one of the probe's hues", name, c)
		}
	}
}

// TestAirBandColours holds FR-016 as amended: the smiling faces yellow,
// moderate amber, the rest red.
func TestAirBandColours(t *testing.T) {
	want := []struct {
		band domain.AirBand
		c    color.RGBA
	}{{domain.AirGood, Yellow}, {domain.AirFair, Yellow}, {domain.AirModerate, Amber}, {domain.AirPoor, Red}, {domain.AirVeryPoor, Red}, {domain.AirExtremelyPoor, Red}}
	for _, w := range want {
		if got := AirBand(w.band); got != w.c {
			t.Errorf("%v: %v, want %v", w.band, got, w.c)
		}
	}
}
