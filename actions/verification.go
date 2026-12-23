package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
	"app/sim"
)

// VerifyTournament replays a tournament from its seed and lists every way the
// database differs. An empty list means no event was lost, repeated, or
// changed, whatever happened to the workers in between.
func VerifyTournament(ctx context.Context, tournamentID int64) ([]string, error) {
	tournament, err := model.Query[models.Tournament]().Find(ctx, tournamentID)
	if err != nil {
		return nil, err
	}
	matches, err := model.Query[models.Match]().
		With("tournament", "home", "away", "events").
		WhereEq("tournament_id", tournamentID).
		OrderBy("round").OrderBy("slot").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	problems := []string{}
	winners := map[[2]int]int64{}
	for _, match := range matches {
		if match.Status != models.MatchFinished || match.WinnerTeamID == nil {
			problems = append(problems, fmt.Sprintf("round %d match %d is %s", match.Round, match.Slot, match.Status))
			continue
		}
		winners[[2]int{match.Round, match.Slot}] = *match.WinnerTeamID
		for _, problem := range verifyMatch(match) {
			problems = append(problems, fmt.Sprintf("round %d match %d: %s", match.Round, match.Slot, problem))
		}
	}

	return append(problems, verifyBracket(tournament, matches, winners)...), nil
}

func verifyMatch(match models.Match) []string {
	problems := []string{}
	recorded := map[int]models.MatchEvent{}
	home, away := 0, 0

	for _, event := range match.Events {
		recorded[event.Seq] = event
		if event.Kind != sim.Goal || event.Disallowed {
			continue
		}
		if *event.TeamID == *match.HomeTeamID {
			home++
		} else {
			away++
		}
	}
	if home != match.HomeScore || away != match.AwayScore {
		problems = append(problems, fmt.Sprintf("the score is %d–%d but its goals say %d–%d",
			match.HomeScore, match.AwayScore, home, away))
	}

	expected := 2
	for segment := range sim.Segments {
		for _, event := range match.Fixture().Segment(segment) {
			expected++
			if got, ok := recorded[event.Seq]; !ok || got.Kind != event.Kind || got.Player != event.Player {
				problems = append(problems, fmt.Sprintf("event %d (%s) is missing or changed", event.Seq, event.Kind))
			}
		}
	}
	for _, event := range match.Events {
		if event.Kind == sim.Disallowed || event.Kind == sim.Shootout {
			expected++
		}
	}
	if len(match.Events) != expected {
		problems = append(problems, fmt.Sprintf("it has %d events, want %d", len(match.Events), expected))
	}

	return problems
}

func verifyBracket(tournament models.Tournament, matches []models.Match, winners map[[2]int]int64) []string {
	problems := []string{}

	for _, match := range matches {
		if match.Round == 1 || match.HomeTeamID == nil || match.AwayTeamID == nil {
			continue
		}
		if *match.HomeTeamID != winners[[2]int{match.Round - 1, match.Slot * 2}] ||
			*match.AwayTeamID != winners[[2]int{match.Round - 1, match.Slot*2 + 1}] {
			problems = append(problems, fmt.Sprintf("round %d match %d has a team that didn't win its way there",
				match.Round, match.Slot))
		}
	}
	if len(matches) != sim.Teams-1 {
		problems = append(problems, fmt.Sprintf("the bracket has %d matches, want %d", len(matches), sim.Teams-1))
	}
	if tournament.ChampionTeamID == nil || *tournament.ChampionTeamID != winners[[2]int{sim.Rounds, 0}] {
		problems = append(problems, "the champion didn't win the final")
	}

	return problems
}
