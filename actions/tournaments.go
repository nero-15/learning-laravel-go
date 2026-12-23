package actions

import (
	"context"
	"maps"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/events"
	"app/models"
	"app/sim"
)

// DrawTournament creates the tournament of a workflow run, with its teams and
// its whole bracket. Drawing for the same run again returns the first draw.
func DrawTournament(
	ctx context.Context,
	runID workflow.RunID,
	seed int64,
	segmentSeconds int,
) (models.Tournament, error) {
	existing, err := model.Query[models.Tournament]().WhereEq("run_id", runID).First(ctx)
	if err == nil || !db.IsNotFound(err) {
		return existing, err
	}

	tournament := models.Tournament{
		Seed:           seed,
		Status:         models.TournamentLive,
		SegmentSeconds: segmentSeconds,
		RunID:          runID,
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &tournament); err != nil {
			return err
		}
		teams, err := createTeams(ctx, tournament)
		if err != nil {
			return err
		}
		if err := createBracket(ctx, tournament, teams); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.BracketAdvanced{TournamentID: tournament.ID})
	})

	return tournament, err
}

func createTeams(ctx context.Context, tournament models.Tournament) ([]models.Team, error) {
	teams := make([]models.Team, sim.Teams)
	for i, drawn := range sim.Draw(tournament.Seed) {
		teams[i] = models.Team{
			TournamentID: tournament.ID,
			Name:         drawn.Name,
			Short:        drawn.Short,
			Color:        drawn.Color,
			Strength:     drawn.Strength,
			Squad:        db.NewJSON(drawn.Squad),
		}
		if err := model.Create(ctx, &teams[i]); err != nil {
			return nil, err
		}
	}

	return teams, nil
}

func createBracket(ctx context.Context, tournament models.Tournament, teams []models.Team) error {
	for round := 1; round <= sim.Rounds; round++ {
		for slot := range MatchesIn(round) {
			match := models.Match{
				TournamentID: tournament.ID,
				Round:        round,
				Slot:         slot,
				Status:       models.MatchScheduled,
			}
			if round == 1 {
				match.HomeTeamID, match.AwayTeamID = &teams[slot*2].ID, &teams[slot*2+1].ID
			}
			if err := model.Create(ctx, &match); err != nil {
				return err
			}
		}
	}

	return nil
}

// MatchesIn returns how many matches a round has.
func MatchesIn(round int) int {
	return sim.Teams >> round
}

// AdvanceWinner puts the winner of a match in its place in the next round.
func AdvanceWinner(ctx context.Context, matchID, winnerTeamID int64) error {
	match, err := model.Find[models.Match](ctx, matchID)
	if err != nil {
		return err
	}

	if match.Round < sim.Rounds {
		place := "home_team_id"
		if match.Slot%2 == 1 {
			place = "away_team_id"
		}
		_, err := model.Query[models.Match]().
			WhereEq("tournament_id", match.TournamentID).
			WhereEq("round", match.Round+1).
			WhereEq("slot", match.Slot/2).
			Update(ctx, db.Values{place: winnerTeamID})
		if err != nil {
			return err
		}
	}

	return event.Dispatch(ctx, events.BracketAdvanced{TournamentID: match.TournamentID})
}

func CrownChampion(ctx context.Context, tournamentID, teamID int64) error {
	return endTournament(ctx, tournamentID, db.Values{
		"status":           models.TournamentFinished,
		"champion_team_id": teamID,
	})
}

// TournamentAttribute labels the workflow run of a match with its tournament.
const TournamentAttribute = "tournament"

// AbandonRun cleans up after a workflow run that failed or was cancelled. A
// lost match takes its tournament with it, and a lost tournament its matches,
// so nothing keeps playing and the next tournament may start.
func AbandonRun(ctx context.Context, runID workflow.RunID, reason string) error {
	tournament, err := model.Query[models.Tournament]().
		WhereEq("run_id", runID).
		WhereEq("status", models.TournamentLive).
		First(ctx)
	if db.IsNotFound(err) {
		return abandonTournamentOf(ctx, runID, reason)
	}
	if err != nil {
		return err
	}

	if err := endTournament(ctx, tournament.ID, db.Values{"status": models.TournamentAbandoned}); err != nil {
		return err
	}

	return cancelMatches(ctx, tournament.ID, reason)
}

func abandonTournamentOf(ctx context.Context, matchRunID workflow.RunID, reason string) error {
	match, err := model.Query[models.Match]().With("tournament").WhereEq("run_id", matchRunID).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || match.Tournament.Status != models.TournamentLive {
		return err
	}

	_, err = workflow.Cancel(ctx, match.Tournament.RunID, reason)

	return err
}

func cancelMatches(ctx context.Context, tournamentID int64, reason string) error {
	runs, err := workflow.Runs(ctx, workflow.Filter{
		Attributes: map[string]string{TournamentAttribute: strconv.FormatInt(tournamentID, 10)},
	})
	if err != nil {
		return err
	}

	for _, run := range runs {
		if _, err := workflow.Cancel(ctx, run.ID, reason); err != nil {
			return err
		}
	}

	return nil
}

func endTournament(ctx context.Context, tournamentID int64, ending db.Values) error {
	changes := maps.Clone(ending)
	changes["finished_at"] = date.Now(ctx)

	_, err := model.Query[models.Tournament]().WhereEq("id", tournamentID).Update(ctx, changes)
	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.BracketAdvanced{TournamentID: tournamentID})
}
