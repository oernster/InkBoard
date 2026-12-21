// Package openmeteo reads the forecast and air quality from the Open-Meteo
// APIs (no key; CC BY 4.0). Times are requested as Unix instants with daily
// aggregation over the configured zone's local days.
package openmeteo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"remarkablepro-display/internal/domain"
)

// Default endpoints; tests substitute an httptest server.
const (
	ForecastURL = "https://api.open-meteo.com/v1/forecast"
	AirURL      = "https://air-quality-api.open-meteo.com/v1/air-quality"
	// MaxBody caps a response before it is parsed; a forecast is about 5 KB.
	MaxBody      = 1 << 20
	forecastDays = 7
	coordDigits  = 4
)

const (
	currentFields = "temperature_2m,relative_humidity_2m,is_day,weather_code,surface_pressure,wind_speed_10m,wind_direction_10m"
	hourlyFields  = "temperature_2m,precipitation_probability"
	dailyFields   = "weather_code,temperature_2m_max,temperature_2m_min,sunrise,sunset,uv_index_max,moon_phase"
	airFields     = "european_aqi,pm2_5,pm10,nitrogen_dioxide,sulphur_dioxide"
)

// ErrMalformed reports a response whose shape cannot be trusted.
var ErrMalformed = errors.New("malformed Open-Meteo response")

// Client implements the application's WeatherSource and AirSource.
type Client struct {
	http        *http.Client
	forecastURL string
	airURL      string
}

// New builds a client against the given endpoints.
func New(client *http.Client, forecastURL, airURL string) Client {
	return Client{http: client, forecastURL: forecastURL, airURL: airURL}
}

type forecastBody struct {
	Current struct {
		Time        int64   `json:"time"`
		Temperature float64 `json:"temperature_2m"`
		Humidity    float64 `json:"relative_humidity_2m"`
		IsDay       int     `json:"is_day"`
		Code        int     `json:"weather_code"`
		Pressure    float64 `json:"surface_pressure"`
		WindSpeed   float64 `json:"wind_speed_10m"`
		WindFrom    float64 `json:"wind_direction_10m"`
	} `json:"current"`
	Hourly struct {
		Time        []int64   `json:"time"`
		Temperature []float64 `json:"temperature_2m"`
		RainChance  []*int    `json:"precipitation_probability"`
	} `json:"hourly"`
	Daily struct {
		Time    []int64    `json:"time"`
		Code    []int      `json:"weather_code"`
		Max     []float64  `json:"temperature_2m_max"`
		Min     []float64  `json:"temperature_2m_min"`
		Sunrise []int64    `json:"sunrise"`
		Sunset  []int64    `json:"sunset"`
		UVMax   []*float64 `json:"uv_index_max"`
		Moon    []float64  `json:"moon_phase"`
	} `json:"daily"`
}

// Weather fetches current conditions, the hourly outlook and daily forecast.
func (c Client) Weather(ctx context.Context, s domain.Settings) (domain.Weather, error) {
	q := place(s)
	q.Set("current", currentFields)
	q.Set("hourly", hourlyFields)
	q.Set("daily", dailyFields)
	q.Set("wind_speed_unit", "kmh")
	q.Set("timezone", s.Zone.String())
	q.Set("timeformat", "unixtime")
	q.Set("forecast_days", strconv.Itoa(forecastDays))
	var b forecastBody
	if err := c.get(ctx, c.forecastURL, q, &b); err != nil {
		return domain.Weather{}, err
	}
	return toWeather(b)
}

func toWeather(b forecastBody) (domain.Weather, error) {
	h, d := b.Hourly, b.Daily
	if b.Current.Time == 0 || !sameLength(len(h.Time), len(h.Temperature), len(h.RainChance)) ||
		!sameLength(len(d.Time), len(d.Code), len(d.Max), len(d.Min), len(d.Sunrise), len(d.Sunset), len(d.UVMax), len(d.Moon)) {
		return domain.Weather{}, ErrMalformed
	}
	cur := b.Current
	w := domain.Weather{Current: domain.Current{
		Time: unix(cur.Time), TemperatureC: cur.Temperature, Code: cur.Code, IsDay: cur.IsDay == 1,
		WindKmh: cur.WindSpeed, WindFromDegrees: cur.WindFrom, HumidityPercent: cur.Humidity, PressureHPa: cur.Pressure,
	}}
	for i := range h.Time {
		hour := domain.Hour{Time: unix(h.Time[i]), TemperatureC: h.Temperature[i]}
		if h.RainChance[i] != nil {
			hour.RainChancePercent = *h.RainChance[i]
		}
		w.Hours = append(w.Hours, hour)
	}
	for i := range d.Time {
		day := domain.Day{
			Date: unix(d.Time[i]), MaxC: d.Max[i], MinC: d.Min[i], Code: d.Code[i],
			Sunrise: unix(d.Sunrise[i]), Sunset: unix(d.Sunset[i]), MoonPhase: d.Moon[i],
		}
		if d.UVMax[i] != nil {
			day.UVMax = *d.UVMax[i]
		}
		w.Days = append(w.Days, day)
	}
	return w, nil
}

type airBody struct {
	Current *struct {
		EAQI float64 `json:"european_aqi"`
		PM25 float64 `json:"pm2_5"`
		PM10 float64 `json:"pm10"`
		NO2  float64 `json:"nitrogen_dioxide"`
		SO2  float64 `json:"sulphur_dioxide"`
	} `json:"current"`
}

// Air fetches the current European Air Quality Index and pollutants.
func (c Client) Air(ctx context.Context, s domain.Settings) (domain.AirQuality, error) {
	q := place(s)
	q.Set("current", airFields)
	var b airBody
	if err := c.get(ctx, c.airURL, q, &b); err != nil {
		return domain.AirQuality{}, err
	}
	if b.Current == nil {
		return domain.AirQuality{}, ErrMalformed
	}
	a := b.Current
	return domain.AirQuality{EAQI: a.EAQI, PM25: a.PM25, PM10: a.PM10, NitrogenDioxide: a.NO2, SulphurDioxide: a.SO2}, nil
}

func place(s domain.Settings) url.Values {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(s.Latitude, 'f', coordDigits, 64))
	q.Set("longitude", strconv.FormatFloat(s.Longitude, 'f', coordDigits, 64))
	return q
}

func (c Client) get(ctx context.Context, base string, q url.Values, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("open-meteo: HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, MaxBody)).Decode(into); err != nil {
		return fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return nil
}

func unix(sec int64) time.Time { return time.Unix(sec, 0).UTC() }

func sameLength(n ...int) bool {
	for _, x := range n[1:] {
		if x != n[0] {
			return false
		}
	}
	return true
}
