package matches

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	match, err := model.FromRoute[models.Match](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &match, "home", "away"); err != nil {
		return web.Fail(err)
	}

	if !r.IsPrefetch() && r.Header.Get("X-Inertia-Partial-Component") == "" {
		services.From(r).ViewCounts.Add(match.ID)
	}
	channel := events.MatchChannel(match.ID)

	return inertia.Render("Matches/Show", inertia.Props{
		"match": match,

		"score": inertia.Lazy(func(ctx context.Context) (events.Score, error) {
			current, err := model.Find[models.Match](ctx, match.ID)

			return events.ScoreOf(current), err
		}).LiveOn(channel, events.MatchAdvanced{}),

		"events": model.Query[models.MatchEvent]().
			WhereEq("match_id", match.ID).
			OrderByDesc("seq").
			Get,

		"report": inertia.Lazy(func(ctx context.Context) (*models.MatchReport, error) {
			report, err := model.Query[models.MatchReport]().WhereEq("match_id", match.ID).First(ctx)
			if db.IsNotFound(err) {
				return nil, nil
			}

			return &report, err
		}).LiveOn(channel, events.MatchReportPublished{}),

		"views": inertia.Defer(func(ctx context.Context) (int64, error) {
			return db.Table("view_counts").WhereEq("match_id", match.ID).Sum[int64](ctx, "views")
		}).Rescue(),
	})
}
