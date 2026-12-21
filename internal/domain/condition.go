package domain

// Condition groups the WMO weather codes the forecast reports into the kinds
// the dashboard draws an icon for.
type Condition int

const (
	ConditionUnknown Condition = iota
	ConditionClear
	ConditionMainlyClear
	ConditionPartlyCloudy
	ConditionOvercast
	ConditionFog
	ConditionDrizzle
	ConditionRain
	ConditionShowers
	ConditionSnow
	ConditionThunder
)

// WMO 4677 code groups as published by Open-Meteo.
var conditionByCode = map[int]Condition{
	0: ConditionClear, 1: ConditionMainlyClear, 2: ConditionPartlyCloudy, 3: ConditionOvercast,
	45: ConditionFog, 48: ConditionFog,
	51: ConditionDrizzle, 53: ConditionDrizzle, 55: ConditionDrizzle, 56: ConditionDrizzle, 57: ConditionDrizzle,
	61: ConditionRain, 63: ConditionRain, 65: ConditionRain, 66: ConditionRain, 67: ConditionRain,
	71: ConditionSnow, 73: ConditionSnow, 75: ConditionSnow, 77: ConditionSnow, 85: ConditionSnow, 86: ConditionSnow,
	80: ConditionShowers, 81: ConditionShowers, 82: ConditionShowers,
	95: ConditionThunder, 96: ConditionThunder, 99: ConditionThunder,
}

var conditionText = map[Condition]string{
	ConditionUnknown:      "Unknown",
	ConditionClear:        "Clear",
	ConditionMainlyClear:  "Mainly clear",
	ConditionPartlyCloudy: "Partly cloudy",
	ConditionOvercast:     "Overcast",
	ConditionFog:          "Fog",
	ConditionDrizzle:      "Drizzle",
	ConditionRain:         "Rain",
	ConditionShowers:      "Showers",
	ConditionSnow:         "Snow",
	ConditionThunder:      "Thunderstorm",
}

// ConditionFor maps a WMO code; an unlisted code is ConditionUnknown.
func ConditionFor(code int) Condition {
	return conditionByCode[code]
}

// String is the description shown beside the icon.
func (c Condition) String() string {
	return conditionText[c]
}
