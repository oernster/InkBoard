// Package place finds where the dashboard is from what the user types on a
// computer: a postcode with its country, a place name or coordinates
// (FR-049 to FR-051). Every lookup ends in coordinates; the time zone and
// the warnings follow from them.
package place

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"inkboard/internal/domain"
)

// Candidate is one place a lookup found.
type Candidate struct {
	Latitude  float64
	Longitude float64
	Name      string
	// Area is where it is, to tell matches apart: a region or a state.
	Area string
	// Country is its ISO 3166 alpha-2 code; empty when not known.
	Country string
	// UKCountry, UKRegion and UKCouncil are postcodes.io's for a UK place,
	// which its Met Office region follows from.
	UKCountry string
	UKRegion  string
	UKCouncil string
}

// UKPostcodes finds a UK postcode and the postcode nearest to coordinates.
type UKPostcodes interface {
	Postcode(ctx context.Context, postcode string) (Candidate, error)
	Nearest(ctx context.Context, latitude, longitude float64) (Candidate, error)
}

// Postcodes finds a postcode in any other country.
type Postcodes interface {
	Postcode(ctx context.Context, country, postcode string) ([]Candidate, error)
}

// Names finds places by name.
type Names interface {
	Search(ctx context.Context, name string) ([]Candidate, error)
}

// Zones reads the time zone at coordinates.
type Zones interface {
	Zone(ctx context.Context, latitude, longitude float64) (string, error)
}

// Services are the lookups a search may use.
type Services struct {
	UK    UKPostcodes
	World Postcodes
	Names Names
	Zones Zones
}

// Query is what the user typed: exactly one of a postcode (with Country), a
// Name or coordinates (HasCoordinates). Pick chooses among several matches,
// counted from one; Label replaces the found name; Region gives the Met
// Office region by hand, for a Scottish place.
type Query struct {
	Country        string
	Postcode       string
	Name           string
	Latitude       float64
	Longitude      float64
	HasCoordinates bool
	Pick           int
	Label          string
	Region         string
}

var (
	// ErrQuery is a query that gives other than one way to find the place.
	ErrQuery = errors.New("give one of: a postcode with its country, a place name or a latitude with a longitude")
	// ErrNoCountry is a postcode without its country.
	ErrNoCountry = errors.New("a postcode needs its country, such as gb, us or de")
	// ErrNotFound is a lookup that found nothing.
	ErrNotFound = errors.New("no such place")
	// ErrSeveral is a lookup that found more than one place and no pick.
	ErrSeveral = errors.New("several places match; choose one with -pick")
	// ErrPick is a pick that is not one of the matches.
	ErrPick = errors.New("no such match")
	// ErrName is a name the screen cannot show: none or too long.
	ErrName = errors.New("give the place a name with -label")
	// ErrRegion is a UK place whose Met Office region does not follow from
	// what is known of it; also a hand-given region of the wrong form.
	ErrRegion = errors.New("give its Met Office region with -region")
)

// Find looks the place up. With several matches and no pick, it answers
// ErrSeveral with the matches, for the user to choose among.
func Find(ctx context.Context, svc Services, q Query) (domain.Place, []Candidate, error) {
	found, err := candidates(ctx, svc, q)
	if err != nil {
		return domain.Place{}, nil, err
	}
	c, err := choose(found, q.Pick)
	if err != nil {
		return domain.Place{}, found, err
	}
	p := domain.Place{Latitude: c.Latitude, Longitude: c.Longitude, Name: c.Name, Warnings: domain.ProviderFor(c.Country)}
	if q.Label != "" {
		p.Name = q.Label
	}
	if strings.TrimSpace(p.Name) == "" || len([]rune(p.Name)) > domain.MaxPlaceName {
		return domain.Place{}, nil, fmt.Errorf("%w (at most %d characters; found %q)", ErrName, domain.MaxPlaceName, p.Name)
	}
	if p.Zone, err = svc.Zones.Zone(ctx, c.Latitude, c.Longitude); err != nil {
		return domain.Place{}, nil, err
	}
	if p.Warnings == domain.ProviderMetOffice {
		if p.Region, err = region(ctx, svc, c, q.Region); err != nil {
			return domain.Place{}, nil, err
		}
	}
	return p, nil, nil
}

// candidates are the places the query's one way of finding them gives.
func candidates(ctx context.Context, svc Services, q Query) ([]Candidate, error) {
	ways := 0
	for _, given := range []bool{q.Postcode != "", q.Name != "", q.HasCoordinates} {
		if given {
			ways++
		}
	}
	country := strings.ToLower(q.Country)
	switch {
	case ways != 1:
		return nil, ErrQuery
	case q.HasCoordinates:
		return []Candidate{{Latitude: q.Latitude, Longitude: q.Longitude, Country: country}}, nil
	case q.Name != "":
		return svc.Names.Search(ctx, q.Name)
	case country == "":
		return nil, ErrNoCountry
	case country == domain.CountryUK:
		c, err := svc.UK.Postcode(ctx, q.Postcode)
		return []Candidate{c}, err
	}
	found, err := svc.World.Postcode(ctx, country, q.Postcode)
	for i := range found {
		found[i].Country = country
	}
	return found, err
}

// choose is the one match, else the one picked.
func choose(found []Candidate, pick int) (Candidate, error) {
	switch {
	case len(found) == 0:
		return Candidate{}, ErrNotFound
	case pick == 0 && len(found) == 1:
		return found[0], nil
	case pick == 0:
		return Candidate{}, ErrSeveral
	case pick < 1 || pick > len(found):
		return Candidate{}, fmt.Errorf("%w: %d of %d", ErrPick, pick, len(found))
	}
	return found[pick-1], nil
}

// region is a UK place's Met Office region: the one given by hand, else the
// one its postcode's country, region and council area map to, read from the
// nearest postcode when it was found another way (FR-051).
func region(ctx context.Context, svc Services, c Candidate, given string) (string, error) {
	if given != "" {
		if !domain.IsRegionCode(given) {
			return "", fmt.Errorf("%w (got %q)", ErrRegion, given)
		}
		return given, nil
	}
	if c.UKCountry == "" {
		near, err := svc.UK.Nearest(ctx, c.Latitude, c.Longitude)
		if err != nil {
			return "", err
		}
		c.UKCountry, c.UKRegion, c.UKCouncil = near.UKCountry, near.UKRegion, near.UKCouncil
	}
	code, ok := domain.MetOfficeRegion(c.UKCountry, c.UKRegion, c.UKCouncil)
	if !ok {
		return "", fmt.Errorf("%w; %s has more than one:\n%s", ErrRegion, c.UKCountry, scottish())
	}
	return code, nil
}

// scottish lists Scotland's regions, one a line, to choose among.
func scottish() string {
	lines := make([]string, 0, len(domain.ScottishRegions))
	for _, r := range domain.ScottishRegions {
		lines = append(lines, "  "+r[0]+"  "+r[1])
	}
	return strings.Join(lines, "\n")
}

// Describe says what a lookup found, a line each: the name and coordinates,
// the time zone and where warnings will come from.
func Describe(p domain.Place) string {
	warnings := p.Warnings.String()
	if p.Warnings == domain.ProviderMetOffice {
		warnings += ", region " + p.Region
	}
	return fmt.Sprintf("  %s at %.4f, %.4f\n  time zone %s\n  warnings %s", p.Name, p.Latitude, p.Longitude, p.Zone, warnings)
}
