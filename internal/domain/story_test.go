package domain

import (
	"reflect"
	"testing"
)

func TestIsWebLink(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"https://example.com/a":   true,
		" HTTPS://example.com/a ": true,
		"http://example.com/a":    false,
		"https://":                false,
		"":                        false,
		"ftp://example.com":       false,
	}
	for link, want := range cases {
		if got := IsWebLink(link); got != want {
			t.Errorf("IsWebLink(%q) = %v, want %v", link, got, want)
		}
	}
}

// fitsChars fits any line of at most n characters.
func fitsChars(n int) func(string) bool {
	return func(s string) bool { return len([]rune(s)) <= n }
}

func TestPageLinesWrapsSeparatesAndSplits(t *testing.T) {
	t.Parallel()
	paragraphs := []string{"one two three four", "  ", "five six", "seven"}
	got := PageLines(paragraphs, fitsChars(9), 3)
	want := [][]string{
		{"one two", "three", "four"},
		// The separator would open this page, so it is dropped.
		{"five six", "", "seven"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pages = %q, want %q", got, want)
	}
}

func TestPageLinesKeepsAWordTooLongForALine(t *testing.T) {
	t.Parallel()
	got := PageLines([]string{"enormous a"}, fitsChars(3), 5)
	want := [][]string{{"enormous", "a"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pages = %q, want %q", got, want)
	}
}

func TestPageLinesAlwaysGivesOnePage(t *testing.T) {
	t.Parallel()
	if got := PageLines(nil, fitsChars(9), 3); !reflect.DeepEqual(got, [][]string{{}}) {
		t.Fatalf("no paragraphs gave %q, want one empty page", got)
	}
	got := PageLines([]string{"a b"}, fitsChars(1), 0)
	if want := [][]string{{"a"}, {"b"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("perPage 0 gave %q, want %q", got, want)
	}
}
