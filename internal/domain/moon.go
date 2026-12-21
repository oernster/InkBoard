package domain

import "math"

// MoonPhase is one of the eight named phases (FR-012).
type MoonPhase int

const (
	MoonNew MoonPhase = iota
	MoonWaxingCrescent
	MoonFirstQuarter
	MoonWaxingGibbous
	MoonFull
	MoonWaningGibbous
	MoonLastQuarter
	MoonWaningCrescent
	moonPhaseCount
)

var moonText = []string{
	"New moon", "Waxing crescent", "First quarter", "Waxing gibbous",
	"Full moon", "Waning gibbous", "Last quarter", "Waning crescent",
}

// MoonPhaseFor names the phase of a cycle fraction where 0 is the new moon and
// 0.5 the full moon, as Open-Meteo reports it. Each named phase is centred on
// its point, so 0.5 plus or minus one sixteenth is the full moon.
func MoonPhaseFor(fraction float64) MoonPhase {
	f := fraction - math.Floor(fraction)
	return MoonPhase(int(math.Round(f*float64(moonPhaseCount))) % int(moonPhaseCount))
}

func (p MoonPhase) String() string { return moonText[p] }

// MoonLit reports which side is lit and how much of the disc, from 0 at new moon
// to 1 at full moon, for drawing the icon.
func MoonLit(fraction float64) (litFraction float64, waxing bool) {
	f := fraction - math.Floor(fraction)
	const half = 0.5
	return (1 - math.Cos(2*math.Pi*f)) / 2, f < half
}
