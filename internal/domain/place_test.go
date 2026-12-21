package domain

import "testing"

func TestProvidersReadAndWriteTheirWords(t *testing.T) {
	t.Parallel()
	for _, p := range []WarningProvider{ProviderMetOffice, ProviderNWS, ProviderNone} {
		if got, ok := ParseWarningProvider(p.String()); !ok || got != p {
			t.Errorf("%q read back as %v, %v", p.String(), got, ok)
		}
	}
	if _, ok := ParseWarningProvider("bbc"); ok {
		t.Error(`"bbc" read as a provider`)
	}
}

func TestProviderForFollowsTheCountry(t *testing.T) {
	t.Parallel()
	for country, want := range map[string]WarningProvider{"gb": ProviderMetOffice, "GB": ProviderMetOffice, "us": ProviderNWS, "de": ProviderNone, "": ProviderNone} {
		if got := ProviderFor(country); got != want {
			t.Errorf("%q: %v, want %v", country, got, want)
		}
	}
}

// TestMetOfficeRegionReadsRegionThenCountry uses the answers measured from
// postcodes.io on 2026-12-21.
func TestMetOfficeRegionReadsRegionThenCountry(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		country, region, want string
		ok                    bool
	}{
		{"England", "London", "se", true},
		{"England", "Yorkshire and The Humber", "yh", true},
		{"Wales", "", "wl", true},
		{"Northern Ireland", "", "ni", true},
		{"Scotland", "", "", false},
	} {
		if got, ok := MetOfficeRegion(c.country, c.region); got != c.want || ok != c.ok {
			t.Errorf("%s, %q: %q %v", c.country, c.region, got, ok)
		}
	}
}

// TestWarningLevelFromSeverityFollowsFR052 maps each US severity.
func TestWarningLevelFromSeverityFollowsFR052(t *testing.T) {
	t.Parallel()
	for severity, want := range map[string]WarningLevel{"Minor": WarningYellow, "Moderate": WarningYellow, "Severe": WarningAmber, "Extreme": WarningRed, "Unknown": WarningUnknown, "": WarningUnknown} {
		if got := WarningLevelFromSeverity(severity); got != want {
			t.Errorf("%q: %v, want %v", severity, got, want)
		}
	}
}
