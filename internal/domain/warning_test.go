package domain

import "testing"

// TestWarningLevelFromSeverityFollowsFR052 maps each US severity.
func TestWarningLevelFromSeverityFollowsFR052(t *testing.T) {
	t.Parallel()
	for severity, want := range map[string]WarningLevel{"Minor": WarningYellow, "Moderate": WarningYellow, "Severe": WarningAmber, "Extreme": WarningRed, "Unknown": WarningUnknown, "": WarningUnknown} {
		if got := WarningLevelFromSeverity(severity); got != want {
			t.Errorf("%q: %v, want %v", severity, got, want)
		}
	}
}
