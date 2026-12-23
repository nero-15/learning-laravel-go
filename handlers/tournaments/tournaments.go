package tournaments

import (
	"context"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/support/visitors"
	"app/workflows"
)

type NewTournament struct {
	Seed *int64 `json:"seed"`
}

func (f *NewTournament) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Seed, rule.Between(1, workflows.MaxSeed)),
	)
}

func Index(r *web.Request) *web.Response {
	page, err := model.Query[models.Tournament]().With("champion").Latest("id").Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tournaments/Index", inertia.Props{"tournaments": page})
}

func Show(r *web.Request) *web.Response {
	tournament, err := model.FromRoute[models.Tournament](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tournaments/Show", Board(r, model.Query[models.Tournament]().WhereEq("id", tournament.ID)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewTournament]()
	if err != nil {
		return web.Fail(err)
	}

	started, err := workflows.StartTournament(r, form.Seed)
	if err != nil {
		return web.Fail(err)
	}
	if !started {
		return web.Invalid("seed", lang.Get(r, "A tournament is already being played."))
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": lang.Get(r, "The draw is on its way."),
	})

	return web.Redirect("/")
}

// Board holds the props that follow a tournament while it's played.
func Board(r *web.Request, query *model.Builder[models.Tournament]) inertia.Props {
	bracket := broadcast.Public("tournaments")
	visitor := visitors.ID(r)

	return inertia.Props{
		"tournament": inertia.Lazy(func(ctx context.Context) (models.Tournament, error) {
			return query.Scope(models.WithBracket).First(ctx)
		}).LiveOn(bracket, events.BracketAdvanced{}),

		"predictions": inertia.Lazy(func(ctx context.Context) (actions.Predictions, error) {
			tournament, err := query.Scope(models.WithBracket).First(ctx)
			if err != nil {
				return actions.Predictions{}, err
			}

			return actions.PredictionsFor(ctx, tournament, visitor)
		}).LiveOn(bracket, events.BracketAdvanced{}, events.PredictionCast{}).Throttle(3 * time.Second),

		"feed": func(ctx context.Context) ([]models.MatchEvent, error) {
			return model.Query[models.MatchEvent]().
				WhereIn("match_id", model.Query[models.Match]().Select("id").
					WhereIn("tournament_id", query.Limit(1).Select("id"))).
				Latest("id").
				Limit(12).
				Get(ctx)
		},

		"scorers": inertia.Defer(func(ctx context.Context) ([]actions.Scorer, error) {
			tournament, err := query.First(ctx)
			if err != nil {
				return nil, err
			}

			return actions.TopScorers(ctx, tournament.ID)
		}).Rescue().LiveOn(broadcast.Public("matches"), events.MatchAdvanced{}).Throttle(10 * time.Second),
	}
}

// EmptyBoard waits for the first tournament.
func EmptyBoard() inertia.Props {
	return inertia.Props{
		"tournament":  inertia.Live(nil, events.BracketAdvanced{}),
		"predictions": inertia.Live(nil, events.BracketAdvanced{}),
		"feed":        []models.MatchEvent{},
		"scorers":     inertia.Live(nil, events.BracketAdvanced{}),
	}
}
