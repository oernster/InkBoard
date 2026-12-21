package app

import (
	"context"

	"inkboard/internal/application"
	"inkboard/internal/domain"

	"remarkablepro-common/ui/screens"
)

// pickUnits lets the owner choose the units the readings are shown in
// (FR-054), the one in use marked; a choice is saved and put in use at
// once. Back or a minute without a choice keeps s. gone is true when the
// window closed or the run ended.
func (a *App) pickUnits(ctx context.Context, s domain.Settings) (out domain.Settings, gone bool) {
	all := domain.AllUnits()
	i := a.session().Choose(ctx, application.UnitsTitle, application.UnitsChoices(), int(s.Units))
	if i < 0 {
		return s, i == screens.Gone
	}
	chosen, err := application.ChooseUnits(a.d.Settings, s, all[i])
	if err != nil {
		a.d.Log.Printf("%v", err)
	}
	a.d.Log.Printf("units now %s", all[i])
	return chosen, false
}
