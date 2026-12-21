package application

import (
	"context"
	"testing"

	"inkboard/internal/domain"
)

// named answers one warning titled with its own name.
type named string

func (n named) Warnings(context.Context, domain.Settings) ([]domain.Warning, error) {
	return []domain.Warning{{Title: string(n)}}, nil
}

// TestWarningsByAsksTheSourceTheSettingsName checks each provider reaches
// its own source and none answers an empty list.
func TestWarningsByAsksTheSourceTheSettingsName(t *testing.T) {
	t.Parallel()
	w := WarningsBy{MetOffice: named("met"), NWS: named("nws")}
	for p, want := range map[domain.WarningProvider]string{domain.ProviderMetOffice: "met", domain.ProviderNWS: "nws", domain.ProviderNone: ""} {
		ws, err := w.Warnings(context.Background(), domain.Settings{Warnings: p})
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if len(ws) > 0 {
			got = ws[0].Title
		}
		if got != want || ws == nil {
			t.Errorf("%v: %v, want %q", p, ws, want)
		}
	}
}

// TestTheCreditsNameTheWarningsSourceOnlyWhenThereIsOne composes the footer
// for each provider (FR-026, FR-052).
func TestTheCreditsNameTheWarningsSourceOnlyWhenThereIsOne(t *testing.T) {
	t.Parallel()
	for p, want := range map[domain.WarningProvider]string{
		domain.ProviderMetOffice: CreditsPrefix + "Met Office, Sample News",
		domain.ProviderNWS:       CreditsPrefix + "NWS, Sample News",
		domain.ProviderNone:      CreditsPrefix + "Sample News",
	} {
		s := domain.Settings{Warnings: p}
		s.Feed.Name = "Sample News"
		if got := credits(s); got != want {
			t.Errorf("%v: %q, want %q", p, got, want)
		}
	}
}
