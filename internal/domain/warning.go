package domain

import "strings"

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

// severityLevels maps a US National Weather Service alert's severity to the
// strip's level (FR-052).
var severityLevels = map[string]WarningLevel{
	"Minor":    WarningYellow,
	"Moderate": WarningYellow,
	"Severe":   WarningAmber,
	"Extreme":  WarningRed,
}

// WarningLevelFromSeverity reads the level from a US alert's severity: Minor
// and Moderate yellow, Severe amber, Extreme red, anything else unknown.
func WarningLevelFromSeverity(severity string) WarningLevel {
	return severityLevels[severity]
}
