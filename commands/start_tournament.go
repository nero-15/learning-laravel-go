package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/workflows"
)

// StartTournament starts a tournament unless one is being played.
type StartTournament struct {
	seed int64
}

func (*StartTournament) Name() string        { return "matchday:start" }
func (*StartTournament) Description() string { return "Start a tournament unless one is being played" }

func (s *StartTournament) Flags(flags *flag.FlagSet) {
	flags.Int64Var(&s.seed, "seed", 0, "Replay the tournament of this `seed`, or draw a new one with 0")
}

func (s *StartTournament) Run(ctx context.Context, c *console.Console) error {
	var seed *int64
	if s.seed != 0 {
		seed = &s.seed
	}

	started, err := workflows.StartTournament(ctx, seed)
	if err != nil {
		return err
	}
	if !started {
		c.Warn("A tournament is already being played.")

		return console.Exit(3)
	}

	c.Success("Started a tournament.")

	return nil
}
