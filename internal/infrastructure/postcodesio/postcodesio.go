// Package postcodesio finds UK postcodes at postcodes.io (no key): a
// postcode's coordinates, council and region; also the postcode nearest to a
// point (FR-049, FR-051).
package postcodesio

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"inkboard/internal/application/place"
	"inkboard/internal/domain"

	"remarkablepro-common/infrastructure/webjson"
)

// BaseURL is the service's address, ending in a slash.
const BaseURL = "https://api.postcodes.io/"

const (
	service = "postcodes.io"
	// nearestRadius is how far, in metres, the nearest postcode is looked
	// for: the service's own largest.
	nearestRadius = 2000
)

// PostcodesIO implements the place lookup's UKPostcodes.
type PostcodesIO struct {
	client *http.Client
	base   string
}

// New builds the lookup against base, which ends in a slash.
func New(client *http.Client, base string) PostcodesIO {
	return PostcodesIO{client: client, base: base}
}

type result struct {
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	Country       string  `json:"country"`
	Region        string  `json:"region"`
	AdminDistrict string  `json:"admin_district"`
}

func (r result) candidate() place.Candidate {
	area := r.Region
	if area == "" {
		area = r.Country
	}
	return place.Candidate{Latitude: r.Latitude, Longitude: r.Longitude, Name: r.AdminDistrict, Area: area,
		Country: domain.CountryUK, UKCountry: r.Country, UKRegion: r.Region, UKCouncil: r.AdminDistrict}
}

// Postcode finds one postcode, named by its council; an unknown one is
// place.ErrNotFound.
func (p PostcodesIO) Postcode(ctx context.Context, postcode string) (place.Candidate, error) {
	var b struct {
		Result result `json:"result"`
	}
	err := webjson.Get(ctx, p.client, service, p.base+"postcodes/"+url.PathEscape(postcode), nil, &b)
	if errors.Is(err, webjson.ErrNotFound) {
		return place.Candidate{}, fmt.Errorf("%s: %q: %w", service, postcode, place.ErrNotFound)
	}
	if err != nil {
		return place.Candidate{}, err
	}
	return b.Result.candidate(), nil
}

// Nearest finds the postcode nearest to a point; none within reach is
// place.ErrNotFound, since then the point is not in the UK.
func (p PostcodesIO) Nearest(ctx context.Context, latitude, longitude float64) (place.Candidate, error) {
	q := url.Values{}
	q.Set("lat", strconv.FormatFloat(latitude, 'f', -1, 64))
	q.Set("lon", strconv.FormatFloat(longitude, 'f', -1, 64))
	q.Set("radius", strconv.Itoa(nearestRadius))
	q.Set("limit", "1")
	var b struct {
		Result []result `json:"result"`
	}
	if err := webjson.Get(ctx, p.client, service, p.base+"postcodes?"+q.Encode(), nil, &b); err != nil {
		return place.Candidate{}, err
	}
	if len(b.Result) == 0 {
		return place.Candidate{}, fmt.Errorf("%s: no postcode within %d m: %w", service, nearestRadius, place.ErrNotFound)
	}
	return b.Result[0].candidate(), nil
}
