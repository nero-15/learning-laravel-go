package workflows

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/actions"
	"app/models"
	"app/sim"
)

// tournamentKey allows one unfinished tournament at a time.
const tournamentKey = "tournament"

// reportGrace is how much later than its clock a match may report, with every
// goal reviewed and a worker restarting now and then.
const reportGrace = 30 * time.Minute

// RunTournament draws a bracket, starts each round's matches as workflows of
// their own, and waits for their results.
type RunTournament struct {
	Seed           int64 `json:"seed"`
	SegmentSeconds int   `json:"segment_seconds"`
}

func (t RunTournament) Handle(run *workflow.Run) (int64, error) {
	tournamentID, err := run.Step("draw bracket", t.draw(run.ID()))
	if err != nil {
		return 0, err
	}

	results := run.Inbox(ResultsOf(tournamentID))
	reported := map[int64]bool{}
	var winner int64

	for round := 1; round <= sim.Rounds; round++ {
		run.SetAttribute("round", fmt.Sprint(round))
		if err := run.Do(fmt.Sprintf("kick off round %d", round), t.kickOff(tournamentID, round)); err != nil {
			return 0, err
		}

		for finished := 0; finished < actions.MatchesIn(round); {
			result, arrived, err := results.NextWithin(t.resultTimeout())
			if err != nil {
				return 0, err
			}
			if !arrived {
				return 0, errors.New("a match never reported its result")
			}
			if reported[result.MatchID] {
				continue
			}
			reported[result.MatchID] = true
			finished++

			winner = result.WinnerTeamID
			err = run.Do(fmt.Sprintf("advance winner of match %d", result.MatchID), func(ctx context.Context) error {
				return actions.AdvanceWinner(ctx, result.MatchID, result.WinnerTeamID)
			})
			if err != nil {
				return 0, err
			}
		}
	}

	return winner, run.Do("crown champion", func(ctx context.Context) error {
		return actions.CrownChampion(ctx, tournamentID, winner)
	})
}

func (t RunTournament) resultTimeout() time.Duration {
	return sim.Segments*time.Duration(t.SegmentSeconds)*time.Second + reportGrace
}

func (t RunTournament) draw(runID workflow.RunID) func(context.Context) (int64, error) {
	return func(ctx context.Context) (int64, error) {
		tournament, err := actions.DrawTournament(ctx, runID, t.Seed, t.SegmentSeconds)

		return tournament.ID, err
	}
}

func (t RunTournament) kickOff(tournamentID int64, round int) func(context.Context) error {
	return func(ctx context.Context) error {
		matches, err := model.Query[models.Match]().
			WhereEq("tournament_id", tournamentID).
			WhereEq("round", round).
			WhereEq("status", models.MatchScheduled).
			OrderBy("slot").
			Get(ctx)
		if err != nil {
			return err
		}

		for _, match := range matches {
			key := fmt.Sprintf("matches.%d", match.ID)
			_, err := workflow.Attribute("match", fmt.Sprint(match.ID)).
				Attribute(actions.TournamentAttribute, fmt.Sprint(tournamentID)).
				StartOnce(ctx, key, PlayMatch{
					MatchID:        match.ID,
					TournamentID:   tournamentID,
					SegmentSeconds: t.SegmentSeconds,
				})
			if err != nil {
				return err
			}
		}

		return nil
	}
}
