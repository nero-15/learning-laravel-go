package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/services"
	"app/workflows"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	if services.From(ctx).Matchday.AutoStart {
		s.Call("start-tournament", StartNextTournament).EveryFiveMinutes()
	}

	s.Command("workflow:recover").EveryMinute()
	s.Command("workflow:prune").Daily()
}

func StartNextTournament(ctx context.Context) error {
	_, err := workflows.StartTournament(ctx, nil)

	return err
}
