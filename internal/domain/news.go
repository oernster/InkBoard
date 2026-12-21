package domain

import (
	"sort"
	"strings"
	"time"
)

// Headline is one news item (FR-018).
type Headline struct {
	Title       string
	Description string
	Published   time.Time
	// Link is the story's web page (FR-034); empty when the feed gave none.
	Link string
}

// NewestFirst returns the headlines sorted newest first, at most limit of
// them; the input is not changed.
func NewestFirst(items []Headline, limit int) []Headline {
	out := append([]Headline(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Published.After(out[j].Published) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// Warning is one active weather warning (FR-017).
type Warning struct {
	Level WarningLevel
	Title string
}

var warningPrefixes = []struct {
	prefix string
	level  WarningLevel
}{
	{"yellow", WarningYellow},
	{"amber", WarningAmber},
	{"red", WarningRed},
}

// WarningLevelFromTitle reads the level from a Met Office title such as
// "Yellow warning of ice affecting ...".
func WarningLevelFromTitle(title string) WarningLevel {
	t := strings.ToLower(strings.TrimSpace(title))
	for _, p := range warningPrefixes {
		if strings.HasPrefix(t, p.prefix) {
			return p.level
		}
	}
	return WarningUnknown
}

// Ellipsis ends text that was cut to fit (FR-019).
const Ellipsis = "…"

// FitWords returns text unchanged when it fits; otherwise the longest run of
// whole words that fits once the ellipsis is added. fits measures a candidate
// string against the space available. A first word too long on its own is
// returned as the ellipsis alone.
func FitWords(text string, fits func(string) bool) string {
	if fits(text) {
		return text
	}
	words := strings.Fields(text)
	for n := len(words) - 1; n > 0; n-- {
		candidate := strings.Join(words[:n], " ") + Ellipsis
		if fits(candidate) {
			return candidate
		}
	}
	return Ellipsis
}

// WrapWords breaks text into at most maxLines lines of whole words. Every line
// but the last takes as many words as fit; the last takes the rest through
// FitWords. A word too long for an empty line is placed alone so the text
// always advances.
func WrapWords(text string, fits func(string) bool, maxLines int) []string {
	words := strings.Fields(text)
	var lines []string
	for len(words) > 0 && len(lines) < maxLines {
		if len(lines) == maxLines-1 {
			return append(lines, FitWords(strings.Join(words, " "), fits))
		}
		n := 1
		for n < len(words) && fits(strings.Join(words[:n+1], " ")) {
			n++
		}
		lines = append(lines, strings.Join(words[:n], " "))
		words = words[n:]
	}
	return lines
}
