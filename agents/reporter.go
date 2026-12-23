package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/ai"

	"app/models"
)

// Facts is everything the reporter may write about.
type Facts struct {
	Round         int    `json:"round"`
	Winner        string `json:"winner"`
	Loser         string `json:"loser"`
	WinnerScore   int    `json:"winner_score"`
	LoserScore    int    `json:"loser_score"`
	WinnerPens    *int   `json:"winner_penalties,omitempty"`
	LoserPens     *int   `json:"loser_penalties,omitempty"`
	Goals         []Goal `json:"goals"`
	GoalsReversed int    `json:"goals_reversed_by_video"`
}

type Goal struct {
	Minute int    `json:"minute"`
	Team   string `json:"team"`
	Player string `json:"player"`
}

var reporter = ai.Agent("match-reporter").
	Instructions("You report on an invented football cup. Use only the facts in the JSON you receive, " +
		"never add players, quotes, or statistics, and keep a dry newspaper tone.").
	Model(ai.Cheapest).
	MaxOutputTokens(800).
	Timeout(45 * time.Second).
	Output[models.Stories]()

// Report writes the match report with the provider that AI_PROVIDER names.
func Report(ctx context.Context, facts Facts) (*ai.Response[models.Stories], error) {
	encoded, err := json.Marshal(facts)
	if err != nil {
		return nil, fmt.Errorf("encode the match facts: %w", err)
	}

	return reporter.Prompt(string(encoded)).Run(ctx)
}
