package predictions

import (
	"slices"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/visitors"
)

type NewPrediction struct {
	TeamID int64 `json:"team_id"`
}

func (f *NewPrediction) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TeamID, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPrediction]()
	if err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("tournament")
	if err != nil {
		return web.Fail(err)
	}
	tournament, err := model.Query[models.Tournament]().Scope(models.WithBracket).Find(r, id)
	if err != nil {
		return web.Fail(err)
	}

	if !tournament.OpenForPredictions() {
		return web.Invalid("team_id", lang.Get(r, "Predictions close when the semi-finals begin."))
	}
	if !slices.ContainsFunc(tournament.Teams, func(team models.Team) bool { return team.ID == form.TeamID }) {
		return web.Invalid("team_id", lang.Get(r, "That team isn't in this tournament."))
	}

	if err := actions.Predict(r, tournament.ID, form.TeamID, visitors.ID(r)); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
