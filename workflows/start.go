package workflows

import (
	"context"
	"math/rand/v2"

	"go.laravel.com/workflow"

	"app/services"
)

const MaxSeed = 999_999

// StartTournament starts a tournament and reports false when one is already
// being played. A nil seed draws a new one.
func StartTournament(ctx context.Context, seed *int64) (bool, error) {
	if seed == nil {
		seed = new(rand.Int64N(MaxSeed) + 1)
	}

	started, err := workflow.StartOnce(ctx, tournamentKey, RunTournament{
		Seed:           *seed,
		SegmentSeconds: services.From(ctx).Matchday.SegmentSeconds,
	})

	return started.Outcome != workflow.StartedExisting, err
}
