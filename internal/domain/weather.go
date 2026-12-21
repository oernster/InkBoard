package domain

import (
	"math"
	"time"
)

// Current is the weather now. WindFromDegrees is the compass bearing the wind
// blows from, as forecasters report it.
type Current struct {
	Time            time.Time
	TemperatureC    float64
	Code            int
	IsDay           bool
	WindKmh         float64
	WindFromDegrees float64
	HumidityPercent float64
	PressureHPa     float64
}

// WindTowardsDegrees is the bearing the wind blows towards, which is where the
// dashboard's arrow points (FR-007).
func (c Current) WindTowardsDegrees() float64 {
	const fullCircle, half = 360.0, 180.0
	d := math.Mod(c.WindFromDegrees+half, fullCircle)
	if d < 0 {
		d += fullCircle
	}
	return d
}

// Hour is one point of the 24-hour outlook.
type Hour struct {
	Time              time.Time
	TemperatureC      float64
	RainChancePercent int
}

// Day is one day of the forecast; Date is local midnight of that day.
type Day struct {
	Date      time.Time
	MaxC      float64
	MinC      float64
	Code      int
	Sunrise   time.Time
	Sunset    time.Time
	UVMax     float64
	MoonPhase float64
}

// Weather is everything one forecast request returns.
type Weather struct {
	Current Current
	Hours   []Hour
	Days    []Day
}

// AirQuality holds the European Air Quality Index and pollutants in µg/m³.
type AirQuality struct {
	EAQI            float64
	PM25            float64
	PM10            float64
	NitrogenDioxide float64
	SulphurDioxide  float64
}

// Battery is the tablet's charge state.
type Battery struct {
	Percent  int
	Charging bool
}

// GoodBatteryPercent is the charge from which the battery counts as good,
// the owner's choice (FR-021 amendment 4).
const GoodBatteryPercent = 70

// Low reports whether the charge is below the threshold (FR-021).
func (b Battery) Low(thresholdPercent int) bool {
	return b.Percent < thresholdPercent
}

// Good reports whether the charge is at or above GoodBatteryPercent.
func (b Battery) Good() bool {
	return b.Percent >= GoodBatteryPercent
}
