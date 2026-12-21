package domain

import "strings"

// webScheme is the only kind of link a story is fetched from (FR-037).
const webScheme = "https://"

// IsWebLink reports whether a headline's link can be fetched: an https
// address with something after the scheme.
func IsWebLink(link string) bool {
	l := strings.ToLower(strings.TrimSpace(link))
	return strings.HasPrefix(l, webScheme) && len(l) > len(webScheme)
}

// PageLines wraps a story's paragraphs into lines that fit and splits them
// into pages of at most perPage lines (FR-035). One empty line separates two
// paragraphs, never at the top of a page. There is always at least one page;
// a perPage below one counts as one.
func PageLines(paragraphs []string, fits func(string) bool, perPage int) [][]string {
	perPage = max(perPage, 1)
	var lines []string
	for _, p := range paragraphs {
		words := strings.Fields(p)
		if len(words) == 0 {
			continue
		}
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		// Every line holds at least one word, so the word count is enough
		// lines for the whole paragraph.
		lines = append(lines, WrapWords(p, fits, len(words))...)
	}
	pages := [][]string{{}}
	for _, line := range lines {
		last := len(pages) - 1
		if len(pages[last]) == perPage {
			pages = append(pages, []string{})
			last++
		}
		if line == "" && len(pages[last]) == 0 {
			continue
		}
		pages[last] = append(pages[last], line)
	}
	return pages
}
