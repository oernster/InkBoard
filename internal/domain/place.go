package domain

import "strings"

// WarningProvider is where the dashboard's warnings come from (FR-053). The
// zero value is the Met Office, so a settings file written before the
// choice existed keeps its warnings.
type WarningProvider int

const (
	ProviderMetOffice WarningProvider = iota
	ProviderNWS
	ProviderNone
)

// providerNames are the settings file's words for each provider, in order.
var providerNames = []string{"metoffice", "nws", "none"}

// String is the provider's word in the settings file.
func (p WarningProvider) String() string { return providerNames[p] }

// ParseWarningProvider reads a settings file's word for a provider; false
// when it names none of them.
func ParseWarningProvider(word string) (WarningProvider, bool) {
	for i, n := range providerNames {
		if n == word {
			return WarningProvider(i), true
		}
	}
	return ProviderMetOffice, false
}

// Countries whose warnings the dashboard can show, as ISO 3166 alpha-2 codes.
const (
	CountryUK = "gb"
	CountryUS = "us"
)

// ProviderFor is the warnings for a place in country, an ISO 3166 alpha-2
// code in either case (FR-051): the Met Office in the UK, the National
// Weather Service in the US, none elsewhere.
func ProviderFor(country string) WarningProvider {
	switch strings.ToLower(country) {
	case CountryUK:
		return ProviderMetOffice
	case CountryUS:
		return ProviderNWS
	}
	return ProviderNone
}

// metOfficeRegions maps postcodes.io's English regions and its countries
// with one Met Office region to the region's code, as measured on
// 2026-12-21 against the Met Office's list of regional feeds (FR-051).
var metOfficeRegions = map[string]string{
	"London":                   "se",
	"South East":               "se",
	"East of England":          "ee",
	"East Midlands":            "em",
	"West Midlands":            "wm",
	"North East":               "ne",
	"North West":               "nw",
	"Yorkshire and The Humber": "yh",
	"South West":               "sw",
	"Wales":                    "wl",
	"Northern Ireland":         "ni",
}

// ScottishRegions are the Met Office's warnings regions in Scotland, code
// then name, from its list of regional feeds as read on 2026-12-21; a
// Scottish place names its own with -region (OQ-PLACE-1).
var ScottishRegions = [][2]string{
	{"dg", "SW Scotland, Lothian Borders"},
	{"gr", "Grampian"},
	{"he", "Highlands & Eilean Siar"},
	{"os", "Orkney & Shetland"},
	{"st", "Strathclyde"},
	{"ta", "Central, Tayside & Fife"},
}

// MetOfficeRegion is the Met Office warnings region for a UK place from
// postcodes.io's country and English region; false when none follows from
// them, as for a Scottish place, whose region depends on its council area
// (OQ-PLACE-1).
func MetOfficeRegion(country, region string) (string, bool) {
	if code, ok := metOfficeRegions[region]; ok {
		return code, true
	}
	code, ok := metOfficeRegions[country]
	return code, ok
}

// Place is where the dashboard is: what the place lookup writes into the
// settings file (FR-049). Region is the Met Office region, set only when
// Warnings is the Met Office.
type Place struct {
	Latitude  float64
	Longitude float64
	Name      string
	Zone      string
	Warnings  WarningProvider
	Region    string
}
