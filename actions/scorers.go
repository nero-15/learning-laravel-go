package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"

	"app/sim"
)

type Scorer struct {
	Player string `json:"player"`
	TeamID int64  `json:"team_id"`
	Goals  int    `json:"goals"`
}

// TopScorers ranks the players of a tournament by goals that counted.
func TopScorers(ctx context.Context, tournamentID int64) ([]Scorer, error) {
	key := fmt.Sprintf("tournaments:%d:scorers", tournamentID)

	return cache.Remember(ctx, key, 3*time.Second, func(ctx context.Context) ([]Scorer, error) {
		return db.Table("match_events as e").
			Join("matches as m", "m.id", "=", "e.match_id").
			Select("e.player", "e.team_id").
			SelectRaw("count(*) as goals").
			WhereEq("m.tournament_id", tournamentID).
			WhereEq("e.kind", sim.Goal).
			WhereEq("e.disallowed", false).
			GroupBy("e.player", "e.team_id").
			OrderByDesc("goals").
			OrderBy("e.player").
			Limit(5).
			Get[Scorer](ctx)
	})
}
