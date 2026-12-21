package domain

// Units is the system the dashboard shows its readings in (FR-054). The
// zero value is metric, so a settings file written before the choice existed
// keeps its readings as they were.
type Units int

const (
	Metric Units = iota
	Imperial
)

// unitNames are the settings file's words for each system, in order.
var unitNames = []string{"metric", "imperial"}

// AllUnits are the systems the owner can choose between, in the order the
// choice screen lists them.
func AllUnits() []Units {
	out := make([]Units, len(unitNames))
	for i := range out {
		out[i] = Units(i)
	}
	return out
}

// String is the system's word in the settings file.
func (u Units) String() string { return unitNames[u] }

// ParseUnits reads a settings file's word for a system; false when it names
// none of them.
func ParseUnits(word string) (Units, bool) {
	for i, n := range unitNames {
		if n == word {
			return Units(i), true
		}
	}
	return Metric, false
}

// Conversion factors from the metric readings the sources give.
const (
	fahrenheitPerCelsius = 9.0 / 5.0
	fahrenheitAtFreezing = 32
	kilometresPerMile    = 1.609344
	hectopascalsPerInch  = 33.8639
)

// Fahrenheit is the temperature c, in degrees Celsius, in degrees Fahrenheit.
func Fahrenheit(c float64) float64 { return c*fahrenheitPerCelsius + fahrenheitAtFreezing }

// MilesPerHour is the speed kmh, in kilometres an hour, in miles an hour.
func MilesPerHour(kmh float64) float64 { return kmh / kilometresPerMile }

// InchesOfMercury is the pressure hpa, in hectopascals, in inches of mercury.
func InchesOfMercury(hpa float64) float64 { return hpa / hectopascalsPerInch }
