package openmeteo

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"inkboard/internal/application/place"
)

// GeocodingURL is Open-Meteo's place search.
const GeocodingURL = "https://geocoding-api.open-meteo.com/v1/search"

// searchCount is how many matches a place search asks for: enough to list
// the places sharing a common name.
const searchCount = 10

// Places implements the place lookup's Names and Zones (FR-049, FR-050).
type Places struct {
	client       Client
	geocodingURL string
}

// NewPlaces builds the place search against geocodingURL, reading time zones
// from the client's forecast.
func NewPlaces(c Client, geocodingURL string) Places {
	return Places{client: c, geocodingURL: geocodingURL}
}

type searchBody struct {
	Results []struct {
		Name        string  `json:"name"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		Admin1      string  `json:"admin1"`
		CountryCode string  `json:"country_code"`
	} `json:"results"`
}

// Search finds places called name; none is an empty list.
func (p Places) Search(ctx context.Context, name string) ([]place.Candidate, error) {
	q := url.Values{}
	q.Set("name", name)
	q.Set("count", strconv.Itoa(searchCount))
	var b searchBody
	if err := p.client.get(ctx, p.geocodingURL, q, &b); err != nil {
		return nil, err
	}
	out := make([]place.Candidate, 0, len(b.Results))
	for _, r := range b.Results {
		out = append(out, place.Candidate{Latitude: r.Latitude, Longitude: r.Longitude, Name: r.Name, Area: r.Admin1, Country: strings.ToLower(r.CountryCode)})
	}
	return out, nil
}

// Zone reads the time zone at coordinates from the forecast's automatic
// zone; the forecast needs one field to answer, so it asks for the cheapest.
func (p Places) Zone(ctx context.Context, latitude, longitude float64) (string, error) {
	q := coords(latitude, longitude)
	q.Set("timezone", "auto")
	q.Set("current", zoneField)
	var b struct {
		Timezone string `json:"timezone"`
	}
	if err := p.client.get(ctx, p.client.forecastURL, q, &b); err != nil {
		return "", err
	}
	if b.Timezone == "" {
		return "", ErrMalformed
	}
	return b.Timezone, nil
}

// zoneField is the one current field a zone lookup asks for.
const zoneField = "temperature_2m"

func coords(latitude, longitude float64) url.Values {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(latitude, 'f', coordDigits, 64))
	q.Set("longitude", strconv.FormatFloat(longitude, 'f', coordDigits, 64))
	return q
}
