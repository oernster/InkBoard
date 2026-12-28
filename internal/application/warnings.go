package application

import (
	"context"

	"inkboard/internal/domain"

	"remarkablepro-common/domain/place"
)

// WarningsBy is the warning source the settings name (FR-053): the Met
// Office or the National Weather Service; for a place with neither, no
// warnings, answered without a request.
type WarningsBy struct {
	MetOffice WarningSource
	NWS       WarningSource
}

// Warnings asks the source the settings name.
func (w WarningsBy) Warnings(ctx context.Context, s domain.Settings) ([]domain.Warning, error) {
	switch s.Warnings {
	case place.MetOffice:
		return w.MetOffice.Warnings(ctx, s)
	case place.NWS:
		return w.NWS.Warnings(ctx, s)
	}
	return []domain.Warning{}, nil
}
