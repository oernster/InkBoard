package domain

import "math"

// AirBand is the European Air Quality Index band (FR-016).
type AirBand int

const (
	AirGood AirBand = iota
	AirFair
	AirModerate
	AirPoor
	AirVeryPoor
	AirExtremelyPoor
)

// Upper bounds of each EAQI band as published with the Open-Meteo Air
// Quality API; a value on a bound belongs to the lower band.
var airBandUpper = []float64{20, 40, 60, 80, 100}

var airBandText = []string{"Good", "Fair", "Moderate", "Poor", "Very poor", "Extremely poor"}

// AirBandFor places an EAQI value in its band.
func AirBandFor(eaqi float64) AirBand {
	for i, upper := range airBandUpper {
		if eaqi <= upper {
			return AirBand(i)
		}
	}
	return AirExtremelyPoor
}

func (b AirBand) String() string { return airBandText[b] }

// UVBand is the WHO UV index band (FR-010).
type UVBand int

const (
	UVLow UVBand = iota
	UVModerate
	UVHigh
	UVVeryHigh
	UVExtreme
)

// WHO bands: 0-2 low, 3-5 moderate, 6-7 high, 8-10 very high, 11+ extreme.
var uvBandUpper = []int{2, 5, 7, 10}

var uvBandText = []string{"Low", "Moderate", "High", "Very high", "Extreme"}

// UVIndex rounds a forecast UV value to the whole index WHO bands use.
func UVIndex(uv float64) int {
	return int(math.Round(math.Max(uv, 0)))
}

// UVBandFor places a UV value in its WHO band.
func UVBandFor(uv float64) UVBand {
	idx := UVIndex(uv)
	for i, upper := range uvBandUpper {
		if idx <= upper {
			return UVBand(i)
		}
	}
	return UVExtreme
}

func (b UVBand) String() string { return uvBandText[b] }

// WindBand groups wind speed for the arrow colour (FR-007), on Beaufort
// boundaries: below force 4, force 4 to 5, force 6 to 7, force 8 and above.
type WindBand int

const (
	WindLight WindBand = iota
	WindModerate
	WindStrong
	WindGale
)

// Lower bounds in km/h of Beaufort forces 4, 6 and 8.
var windBandLower = []float64{20, 39, 62}

// WindBandFor places a speed in km/h in its band.
func WindBandFor(kmh float64) WindBand {
	band := WindLight
	for i, lower := range windBandLower {
		if kmh >= lower {
			band = WindBand(i + 1)
		}
	}
	return band
}

// WarningLevel is a Met Office warning colour (FR-017).
type WarningLevel int

const (
	WarningUnknown WarningLevel = iota
	WarningYellow
	WarningAmber
	WarningRed
)
