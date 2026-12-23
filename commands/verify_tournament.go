package commands

import (
	"context"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/actions"
)

// VerifyTournament compares a finished tournament with a replay of its seed.
type VerifyTournament struct{}

func (*VerifyTournament) Name() string { return "matchday:verify" }
func (*VerifyTournament) Description() string {
	return "Check that a finished tournament lost and repeated nothing"
}

func (*VerifyTournament) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "ID", Description: "The tournament to check", Required: true}}
}

func (*VerifyTournament) Run(ctx context.Context, c *console.Console) error {
	id, err := strconv.ParseInt(c.Args[0], 10, 64)
	if err != nil {
		c.Errorf("%q isn't a tournament ID.", c.Args[0])

		return console.Exit(2)
	}

	problems, err := actions.VerifyTournament(ctx, id)
	if err != nil {
		return err
	}
	if len(problems) == 0 {
		c.Successf("Tournament %d matches its seed exactly.", id)

		return nil
	}
	for _, problem := range problems {
		c.Error(problem)
	}

	return console.Exit(3)
}
