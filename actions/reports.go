package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/agents"
	"app/events"
	"app/models"
	"app/sim"
)

// PublishReport has the newsroom write about a finished match.
func PublishReport(ctx context.Context, matchID int64) error {
	match, err := model.Query[models.Match]().
		With("home", "away").
		WithWhere("events", func(q *model.Builder[models.MatchEvent]) *model.Builder[models.MatchEvent] {
			return q.WhereEq("kind", sim.Goal).OrderBy("seq")
		}).
		Find(ctx, matchID)
	if err != nil {
		return err
	}

	report, err := agents.Report(ctx, factsOf(match))
	if err != nil {
		return err
	}

	_, _, err = model.UpdateOrCreate[models.MatchReport](ctx,
		db.Values{"match_id": match.ID},
		db.Values{"stories": report.Output, "provider": report.Provider, "model_name": report.Model},
	)
	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.MatchReportPublished{MatchID: match.ID})
}

func factsOf(match models.Match) agents.Facts {
	facts := agents.Facts{
		Round:       match.Round,
		Winner:      match.Away.Name,
		Loser:       match.Home.Name,
		WinnerScore: match.AwayScore,
		LoserScore:  match.HomeScore,
		WinnerPens:  match.AwayPenalties,
		LoserPens:   match.HomePenalties,
		Goals:       []agents.Goal{},
	}
	if *match.WinnerTeamID == match.Home.ID {
		facts.Winner, facts.Loser = match.Home.Name, match.Away.Name
		facts.WinnerScore, facts.LoserScore = match.HomeScore, match.AwayScore
		facts.WinnerPens, facts.LoserPens = match.HomePenalties, match.AwayPenalties
	}

	for _, goal := range match.Events {
		if goal.Disallowed {
			facts.GoalsReversed++
			continue
		}
		team := match.Away.Name
		if *goal.TeamID == match.Home.ID {
			team = match.Home.Name
		}
		facts.Goals = append(facts.Goals, agents.Goal{Minute: goal.Minute, Team: team, Player: goal.Player})
	}

	return facts
}
