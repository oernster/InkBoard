package application

import (
	"fmt"
	"strings"

	"inkboard/internal/domain"
)

// unitSystem is how one system of units writes the readings (FR-054): each
// conversion from the metric reading the sources give and the mark that
// follows the number.
type unitSystem struct {
	name         string
	temperature  func(c float64) float64
	degree       string
	speed        func(kmh float64) float64
	speedMark    string
	pressure     func(hpa float64) string
	pressureMark string
}

// Marks written after the numbers; the line's key on the outlook.
const (
	degreeSign        = "°"
	celsius           = degreeSign + "C"
	fahrenheit        = degreeSign + "F"
	kmh               = "km/h"
	mph               = "mph"
	hectopascals      = "hPa"
	inchesOfMercury   = "inHg"
	temperatureLegend = "line: temperature (%s)"
	// UnitsTitle heads the units choice; UnitsMarksBetween joins a
	// system's marks in its choice label.
	UnitsTitle        = "Units"
	unitsNameMarks    = "%s: %s"
	UnitsMarksBetween = ", "
)

var unitSystems = map[domain.Units]unitSystem{
	domain.Metric: {
		name: "Metric", temperature: same, degree: celsius, speed: same, speedMark: kmh,
		pressure: func(hpa float64) string { return fmt.Sprintf("%d %s", roundInt(hpa), hectopascals) }, pressureMark: hectopascals,
	},
	domain.Imperial: {
		name: "Imperial", temperature: domain.Fahrenheit, degree: fahrenheit, speed: domain.MilesPerHour, speedMark: mph,
		pressure: func(hpa float64) string {
			return fmt.Sprintf("%.2f %s", domain.InchesOfMercury(hpa), inchesOfMercury)
		},
		pressureMark: inchesOfMercury,
	},
}

func same(x float64) float64 { return x }

// systemOf is how the readings are written in units.
func systemOf(u domain.Units) unitSystem { return unitSystems[u] }

// degrees is a temperature with the degree sign alone, as beside "Max".
func (u unitSystem) degrees(c float64) string {
	return fmt.Sprintf("%d%s", roundInt(u.temperature(c)), degreeSign)
}

// withUnit is a temperature with its full unit, "14°C", as in the forecast.
func (u unitSystem) withUnit(c float64) string { return u.marked(u.temperature(c)) }

// marked is t, already in this system's scale, with its full unit.
func (u unitSystem) marked(t float64) string { return fmt.Sprintf("%d%s", roundInt(t), u.degree) }

// TemperatureUnit is the mark after a temperature in units, "°C" or "°F".
func TemperatureUnit(u domain.Units) string { return systemOf(u).degree }

// TemperatureLegend is the outlook line's key in units.
func TemperatureLegend(u domain.Units) string {
	return fmt.Sprintf(temperatureLegend, systemOf(u).degree)
}

// UnitsChoices are the labels of the units choice, in domain.AllUnits order:
// each system's name with the marks it writes, "Metric: °C, km/h, hPa".
func UnitsChoices() []string {
	var out []string
	for _, u := range domain.AllUnits() {
		s := systemOf(u)
		marks := strings.Join([]string{s.degree, s.speedMark, s.pressureMark}, UnitsMarksBetween)
		out = append(out, fmt.Sprintf(unitsNameMarks, s.name, marks))
	}
	return out
}

// AxisLabel is the temperature axis's label for t, already in units' scale,
// with its unit, since the chart's side names no other (FR-013 amendment 1).
func AxisLabel(t float64, u domain.Units) string { return systemOf(u).marked(t) }

// ChooseUnits puts a system of units in use and records it (FR-054). On a
// failed save the choice still applies for this run and the error is
// returned.
func ChooseUnits(store SettingsStore, s domain.Settings, u domain.Units) (domain.Settings, error) {
	chosen := s.WithUnits(u)
	if err := store.SaveUnits(u); err != nil {
		return chosen, fmt.Errorf("saving the units: %w", err)
	}
	return chosen, nil
}
