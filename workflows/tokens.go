package workflows

import (
	"fmt"

	"go.laravel.com/workflow"

	"app/models"
)

// Result is what a match reports to the tournament that waits for it.
type Result struct {
	MatchID      int64 `json:"match_id"`
	WinnerTeamID int64 `json:"winner_team_id"`
}

// ReviewOf wakes a match whose goal was decided on. The decision itself is in
// the match's row, where it can be neither late nor given twice.
func ReviewOf(matchID int64, seq int) workflow.Token[models.Decision] {
	return workflow.Token[models.Decision](fmt.Sprintf("matches.%d.reviews.%d", matchID, seq))
}

func ResultsOf(tournamentID int64) workflow.Token[Result] {
	return workflow.Token[Result](fmt.Sprintf("tournaments.%d.results", tournamentID))
}
