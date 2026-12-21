package theme

import (
	"math"
	"testing"

	"remarkablepro-display/internal/domain"
)

// largeText is WCAG 2's AA contrast minimum for large text, which the UV
// band's 52 px word is.
const largeText = 3.0

func TestContrastMatchesWCAG(t *testing.T) {
	if got := Contrast(Black, White); math.Abs(got-21) > 0.01 {
		t.Errorf("black on white is %.2f, want 21", got)
	}
	if got := Contrast(Red, Red); got != 1 {
		t.Errorf("a colour on itself is %.2f, want 1", got)
	}
}

// TestUVBandWordsReadOnTheirBadges holds the owner's choice: whichever of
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
		if c := Contrast(On(bg), bg); c < largeText {
			t.Errorf("%s: contrast %.2f is under %.1f", w.band, c, largeText)
		}
	}
}
