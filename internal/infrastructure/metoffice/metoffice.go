// Package metoffice reads the Met Office's regional weather warnings, an RSS
// feed read with the shared parser.
package metoffice

import (
	"context"
	"net/http"
	"strings"

	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-display/internal/domain"
)

// Regional is the address before the region code.
const Regional = "https://www.metoffice.gov.uk/public/data/PWSCache/WarningsRSS/Region/"

// MetOffice implements the application's WarningSource.
type MetOffice struct {
	client *http.Client
	base   string
}

// New builds the warning source; base ends with the path before the region
// code.
func New(client *http.Client, base string) MetOffice {
	return MetOffice{client: client, base: base}
}

// Warnings returns the region's active warnings; an empty channel is none.
func (m MetOffice) Warnings(ctx context.Context, region string) ([]domain.Warning, error) {
	items, err := feeds.Fetch(ctx, m.client, m.base+region)
	if err != nil {
		return nil, err
	}
	out := []domain.Warning{}
	for _, it := range items {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		out = append(out, domain.Warning{Level: domain.WarningLevelFromTitle(title), Title: title})
	}
	return out, nil
}
