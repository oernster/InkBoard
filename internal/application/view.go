package application

import (
	"fmt"
	"math"
	"time"

	"inkboard/internal/domain"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"

	"remarkablepro-common/application/stamp"
	"remarkablepro-common/domain/place"
)

// Display limits and formats. They live here, beside the only code that uses
// them, so the UI never formats a value itself.
const (
	ForecastDays = 5
	OutlookHours = 24
	dayFormat    = "Mon"
	// The sources of the weather panels, the air-quality panel and the
	// warning panel, each named on its panel's border (FR-047) and in the
	// credits; the news panel names the feed in use (FR-046).
	WeatherCredit   = "Open-Meteo"
	AirCredit       = "CAMS"
	WarningCredit   = "Met Office"
	USWarningCredit = "NWS"
	// CreditsPrefix starts the credits line; the warnings' source follows
	// when there is one, then the news feed in use ends it (FR-026,
	// FR-041). Open-Meteo's licence asks for its address and terms.
	CreditsPrefix  = "Data: " + WeatherCredit + ".com (CC BY 4.0), " + AirCredit + ", "
	creditsBetween = ", "
	unknownBattery = "-%"
	// UpdatedPrefix and NotUpdated are the two forms of the footer's update
	// line and ClockSample its widest time, the shared stamp package's; the
	// painter's fitting test measures both.
	UpdatedPrefix = stamp.UpdatedPrefix
	NotUpdated    = stamp.NotUpdated
	ClockSample   = stamp.ClockSample
)

// DashboardView is everything the screen shows, already formatted. The UI only
// places it (ARCHITECTURE.md 2.2).
type DashboardView struct {
	Date      string
	PlaceName string
	Weather   WeatherView
	Air       AirView
	Warnings  []domain.Warning
	// WarningSource names where the warnings come from, on the strip's
	// border (FR-047, FR-052).
	WarningSource string
	// WarningsStale is true when the warnings shown are older than two
	// cycles (FR-023).
	WarningsStale bool
	News          NewsView
	Updated       string
	Stale         bool
	Battery       BatteryView
	Credits       string
}

// WeatherView covers the header sun and moon, current conditions, the
// outlook and the forecast.
type WeatherView struct {
	HasData     bool
	Stale       bool
	Sunrise     string
	Sunset      string
	Moon        domain.MoonPhase
	MoonPhase   float64
	Temperature string
	// TemperatureUnit follows the temperature, "°C" or "°F"; the
	// outlook's key names it too (FR-054).
	TemperatureUnit   string
	TemperatureLegend string
	Max               string
	Min               string
	Condition         domain.Condition
	IsDay             bool
	Wind              string
	WindUnit          string
	WindTowards       float64
	WindBand          domain.WindBand
	Humidity          string
	Pressure          string
	UVIndex           string
	UVBand            domain.UVBand
	Hours             []HourView
	Axis              []AxisTick
	Days              []DayView
}

// AxisTick is one labelled line of the outlook's temperature scale, lowest
// first.
type AxisTick struct {
	Value float64
	Label string
}

// AxisTicks is how many labelled lines the temperature scale carries.
const AxisTicks = 5

// HourView is one outlook point: Label is its local time and Hour its
// local hour of the day, so the chart can label the hours at the
// tightest even spacing its width allows (FR-013 amendment 5).
// Temperature is in the units in use.
type HourView struct {
	Label             string
	Hour              int
	Temperature       float64
	RainChancePercent int
}

// DayView is one forecast day.
type DayView struct {
	Name      string
	Max       string
	Min       string
	Condition domain.Condition
}

// AirView is the air-quality panel.
type AirView struct {
	HasData bool
	Stale   bool
	Band    domain.AirBand
	PM25    string
	PM10    string
	NO2     string
	SO2     string
}

// NewsView is the headlines panel. Feed names the feed in use, so the
// panel says where its headlines come from.
type NewsView struct {
	Feed      string
	HasData   bool
	Stale     bool
	Headlines []news.Headline
}

// BatteryView is the footer battery indicator.
type BatteryView struct {
	Known    bool
	Text     string
	Fraction float64
	Charging bool
	Low      bool
	Good     bool
}

// ComposeView formats a snapshot for the screen at the given moment, in the
// layout the screen is in.
func ComposeView(s domain.Settings, l surface.Layout, snap domain.Snapshot, battery domain.Battery, batteryErr error, now time.Time) DashboardView {
	v := DashboardView{
		Date:      s.Local(now).Format(stamp.Date),
		PlaceName: s.PlaceName,
		Weather:   composeWeather(s, snap.Weather, now),
		Air:       composeAir(snap.Air, now, s.RefreshInterval),
		News: NewsView{
			Feed: s.Feed.Name, HasData: snap.News.HasData, Stale: snap.News.Stale(now, s.RefreshInterval),
			Headlines: snap.News.Value[:min(len(snap.News.Value), s.HeadlineLimit(l))],
		},
		Warnings:      snap.Warnings.Value,
		WarningsStale: snap.Warnings.Stale(now, s.RefreshInterval),
		Stale:         snap.AnyStale(now, s.RefreshInterval),
		Battery:       composeBattery(battery, batteryErr, s.LowBatteryPercent),
		WarningSource: warningCredits[s.Warnings],
		Credits:       credits(s),
	}
	v.Updated = stamp.Updated(s.Local, snap.LastUpdate())
	return v
}

func composeWeather(s domain.Settings, p domain.Panel[domain.Weather], now time.Time) WeatherView {
	if !p.HasData {
		return WeatherView{}
	}
	w := p.Value
	c := w.Current
	u := systemOf(s.Units)
	v := WeatherView{
		HasData: true, Stale: p.Stale(now, s.RefreshInterval),
		Temperature:     fmt.Sprintf("%d", roundInt(u.temperature(c.TemperatureC))),
		TemperatureUnit: TemperatureUnit(s.Units), TemperatureLegend: TemperatureLegend(s.Units),
		Condition: domain.ConditionFor(c.Code), IsDay: c.IsDay,
		Wind: fmt.Sprintf("%d", roundInt(u.speed(c.WindKmh))), WindUnit: u.speedMark, WindTowards: c.WindTowardsDegrees(),
		WindBand: domain.WindBandFor(c.WindKmh),
		Humidity: fmt.Sprintf("%d", roundInt(c.HumidityPercent)),
		Pressure: u.pressure(c.PressureHPa),
	}
	today, rest := splitDays(s, w.Days, now)
	if today != nil {
		v.Max, v.Min = u.degrees(today.MaxC), u.degrees(today.MinC)
		v.Sunrise = s.Local(today.Sunrise).Format(stamp.Clock)
		v.Sunset = s.Local(today.Sunset).Format(stamp.Clock)
		v.UVIndex = fmt.Sprintf("%d", domain.UVIndex(today.UVMax))
		v.UVBand = domain.UVBandFor(today.UVMax)
		v.Moon, v.MoonPhase = domain.MoonPhaseFor(today.MoonPhase), today.MoonPhase
	}
	for _, d := range rest {
		v.Days = append(v.Days, DayView{
			Name: s.Local(d.Date).Format(dayFormat), Max: u.withUnit(d.MaxC), Min: u.withUnit(d.MinC),
			Condition: domain.ConditionFor(d.Code),
		})
	}
	v.Hours = outlook(s, u, w.Hours, now)
	v.Axis = temperatureAxis(s.Units, v.Hours)
	return v
}

// temperatureAxis picks whole-degree lines, evenly spaced, that span every
// outlook temperature; the step grows until the top line clears the warmest.
func temperatureAxis(units domain.Units, hours []HourView) []AxisTick {
	if len(hours) == 0 {
		return nil
	}
	lo, hi := hours[0].Temperature, hours[0].Temperature
	for _, h := range hours {
		lo, hi = math.Min(lo, h.Temperature), math.Max(hi, h.Temperature)
	}
	gaps := float64(AxisTicks - 1)
	step := math.Max(1, math.Ceil((hi-lo)/gaps))
	start := math.Floor(lo/step) * step
	for start+gaps*step < hi {
		step++
		start = math.Floor(lo/step) * step
	}
	ticks := make([]AxisTick, AxisTicks)
	for i := range ticks {
		value := start + float64(i)*step
		ticks[i] = AxisTick{Value: value, Label: AxisLabel(value, units)}
	}
	return ticks
}

// splitDays finds today's entry by local date and the forecast days after it.
func splitDays(s domain.Settings, days []domain.Day, now time.Time) (*domain.Day, []domain.Day) {
	today := s.Local(now).Format(time.DateOnly)
	for i := range days {
		if s.Local(days[i].Date).Format(time.DateOnly) == today {
			rest := days[i+1:]
			if len(rest) > ForecastDays {
				rest = rest[:ForecastDays]
			}
			return &days[i], rest
		}
	}
	return nil, nil
}

// outlook keeps today's hours, local midnight to midnight (FR-013
// amendment 6): OutlookHours of them, one fewer or more on the day the
// clocks change.
func outlook(s domain.Settings, u unitSystem, hours []domain.Hour, now time.Time) []HourView {
	today := s.Local(now).Format(time.DateOnly)
	var out []HourView
	for _, h := range hours {
		if s.Local(h.Time).Format(time.DateOnly) != today {
			continue
		}
		hv := HourView{Temperature: u.temperature(h.TemperatureC), RainChancePercent: h.RainChancePercent}
		local := s.Local(h.Time)
		hv.Label, hv.Hour = local.Format(stamp.Clock), local.Hour()
		out = append(out, hv)
	}
	return out
}

func composeAir(p domain.Panel[domain.AirQuality], now time.Time, interval time.Duration) AirView {
	if !p.HasData {
		return AirView{}
	}
	a := p.Value
	return AirView{
		HasData: true, Stale: p.Stale(now, interval), Band: domain.AirBandFor(a.EAQI),
		PM25: oneDecimal(a.PM25), PM10: oneDecimal(a.PM10),
		NO2: oneDecimal(a.NitrogenDioxide), SO2: oneDecimal(a.SulphurDioxide),
	}
}

func composeBattery(b domain.Battery, err error, lowPercent int) BatteryView {
	if err != nil {
		return BatteryView{Text: unknownBattery}
	}
	const percent = 100.0
	return BatteryView{
		Known: true, Text: fmt.Sprintf("%d%%", b.Percent), Fraction: float64(b.Percent) / percent,
		Charging: b.Charging, Low: b.Low(lowPercent), Good: b.Good(),
	}
}

func oneDecimal(x float64) string { return fmt.Sprintf("%.1f", x) }

func roundInt(x float64) int { return int(math.Round(x)) }

// warningCredits names each warnings provider; none has no name.
var warningCredits = map[place.Provider]string{
	place.MetOffice: WarningCredit,
	place.NWS:       USWarningCredit,
}

// credits is the footer's credits line: the warnings' source is named only
// when the settings have one (FR-026, FR-052).
func credits(s domain.Settings) string {
	out := CreditsPrefix
	if name := warningCredits[s.Warnings]; name != "" {
		out += name + creditsBetween
	}
	return out + s.Feed.Name
}
