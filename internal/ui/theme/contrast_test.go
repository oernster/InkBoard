package theme

import (
	"testing"

	"inkboard/internal/domain"

	shared "remarkablepro-common/ui/theme"
)

// largeText is WCAG 2's AA contrast minimum for large text, which the UV
// band's 52 px word is.
const largeText = 3.0

// TestUVBandWordsReadOnTheirBadges holds the decision: whichever of
// black and white contrasts more, each clearing the large-text minimum. On
// the pure hues only purple takes white.
func TestUVBandWordsReadOnTheirBadges(t *testing.T) {
	want := []struct {
		band domain.UVBand
		text string
	}{{domain.UVLow, "black"}, {domain.UVModerate, "black"}, {domain.UVHigh, "black"}, {domain.UVVeryHigh, "black"}, {domain.UVExtreme, "white"}}
	for _, w := range want {
		bg := UVBand(w.band)
		got := "black"
		if On(bg) == White {
			got = "white"
		}
		if got != w.text {
			t.Errorf("%s: %s text, want %s", w.band, got, w.text)
		}
		if c := shared.Contrast(On(bg), bg); c < largeText {
			t.Errorf("%s: contrast %.2f is under %.1f", w.band, c, largeText)
		}
	}
}
