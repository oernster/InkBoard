// Package nws reads the US National Weather Service's active alerts for the
// configured point (FR-052): GeoJSON, no key, a User-Agent sent as the
// service asks.
package nws

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"inkboard/internal/domain"

	"remarkablepro-common/infrastructure/webjson"
)

// AlertsURL is the active alerts endpoint.
const AlertsURL = "https://api.weather.gov/alerts/active"

const (
	service = "National Weather Service"
	// geoJSON is the answer asked for; actual is an alert that is not a
	// test or an exercise.
	geoJSON = "application/geo+json"
	actual  = "Actual"
	// coordDigits is as many decimals as the service takes for a point.
	coordDigits = 4
)

// NWS implements the application's WarningSource for a US place.
type NWS struct {
	client *http.Client
	base   string
	agent  string
}

// New builds the source; agent is sent as the User-Agent, naming the app.
func New(client *http.Client, base, agent string) NWS {
	return NWS{client: client, base: base, agent: agent}
}

type alertsBody struct {
	Features []struct {
		Properties struct {
			Event    string `json:"event"`
			Severity string `json:"severity"`
			Status   string `json:"status"`
		} `json:"properties"`
	} `json:"features"`
}

// Warnings returns the alerts in force at the settings' coordinates, each
// named by its event; none is an empty list.
func (n NWS) Warnings(ctx context.Context, s domain.Settings) ([]domain.Warning, error) {
	address := fmt.Sprintf("%s?point=%.*f,%.*f", n.base, coordDigits, s.Latitude, coordDigits, s.Longitude)
	header := http.Header{"User-Agent": {n.agent}, "Accept": {geoJSON}}
	var b alertsBody
	if err := webjson.Get(ctx, n.client, service, address, header, &b); err != nil {
		return nil, err
	}
	out := []domain.Warning{}
	for _, f := range b.Features {
		p := f.Properties
		event := strings.TrimSpace(p.Event)
		if p.Status != actual || event == "" {
			continue
		}
		out = append(out, domain.Warning{Level: domain.WarningLevelFromSeverity(p.Severity), Title: event})
	}
	return out, nil
}
