package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// Predictions is what the visitors expect of a tournament.
type Predictions struct {
	Open  bool          `json:"open"`
	Mine  *int64        `json:"mine"`
	Votes map[int64]int `json:"votes"`
}

func PredictionsFor(ctx context.Context, tournament models.Tournament, visitor string) (Predictions, error) {
	cast := db.Table("predictions").WhereEq("tournament_id", tournament.ID)

	type tally struct {
		TeamID int64
		Votes  int
	}
	tallies, err := cast.Select("team_id").SelectRaw("count(*) as votes").GroupBy("team_id").Get[tally](ctx)
	if err != nil {
		return Predictions{}, err
	}
	mine, err := cast.WhereEq("visitor", visitor).Pluck[int64](ctx, "team_id")
	if err != nil {
		return Predictions{}, err
	}

	predictions := Predictions{Open: tournament.OpenForPredictions(), Votes: map[int64]int{}}
	for _, tally := range tallies {
		predictions.Votes[tally.TeamID] = tally.Votes
	}
	if len(mine) > 0 {
		predictions.Mine = &mine[0]
	}

	return predictions, nil
}

// Predict records the visitor's pick, replacing an earlier one.
func Predict(ctx context.Context, tournamentID, teamID int64, visitor string) error {
	_, _, err := model.UpdateOrCreate[models.Prediction](ctx,
		db.Values{"tournament_id": tournamentID, "visitor": visitor},
		db.Values{"team_id": teamID},
	)
	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.PredictionCast{TournamentID: tournamentID})
}
