// Package newsroom writes match reports without a model, so the application
// runs with no API key and no cost.
package newsroom

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"

	"go.laravel.com/ai"
	"go.laravel.com/lang"

	"app/agents"
	"app/models"
)

const ProviderName = "template"

// Template is an AI provider that fills in sentences from the facts.
type Template struct{}

func (Template) Name() string                 { return ProviderName }
func (Template) DefaultModel(ai.Model) string { return "fill-in-the-blanks" }

func (t Template) GenerateText(ctx context.Context, req ai.TextRequest) (ai.TextStep, error) {
	if len(req.Messages) == 0 {
		return ai.TextStep{}, errors.New("newsroom: the prompt has no facts")
	}

	var facts agents.Facts
	if err := json.Unmarshal([]byte(req.Messages[len(req.Messages)-1].Text()), &facts); err != nil {
		return ai.TextStep{}, fmt.Errorf("newsroom: read the facts: %w", err)
	}

	text, err := json.Marshal(models.Stories{
		Japanese: write(lang.WithLocale(ctx, "ja"), facts),
		English:  write(lang.WithLocale(ctx, "en"), facts),
	})

	return ai.TextStep{
		Text:         string(text),
		FinishReason: ai.FinishStop,
		Model:        req.Model,
		Provider:     ProviderName,
	}, err
}

func (t Template) StreamText(ctx context.Context, req ai.TextRequest) iter.Seq2[ai.StreamChunk, error] {
	return func(yield func(ai.StreamChunk, error) bool) {
		step, err := t.GenerateText(ctx, req)
		if err != nil {
			yield(ai.StreamChunk{}, err)
			return
		}
		if yield(ai.StreamChunk{Kind: ai.ChunkTextDelta, Delta: step.Text}, nil) {
			yield(ai.StreamChunk{Kind: ai.ChunkFinish, FinishReason: step.FinishReason, Model: step.Model}, nil)
		}
	}
}

func write(ctx context.Context, facts agents.Facts) models.Story {
	values := []any{
		"winner", lang.Get(ctx, facts.Winner),
		"loser", lang.Get(ctx, facts.Loser),
		"score", fmt.Sprintf("%d–%d", facts.WinnerScore, facts.LoserScore),
	}

	story := models.Story{
		Headline: lang.Get(ctx, ":winner beat :loser :score", values...),
		Body:     lang.Get(ctx, ":winner beat :loser :score.", values...),
	}
	if facts.WinnerPens != nil && facts.LoserPens != nil {
		values = append(values, "penalties", fmt.Sprintf("%d–%d", *facts.WinnerPens, *facts.LoserPens))
		story = models.Story{
			Headline: lang.Get(ctx, ":winner outlast :loser on penalties", values...),
			Body:     lang.Get(ctx, "It finished :score, and :winner won the shootout :penalties.", values...),
		}
	}

	if goal, scored := decisiveGoal(facts); scored {
		story.Body += lang.Get(ctx, " :player scored the last :winner goal in minute :minute.",
			append(values, "player", lang.Get(ctx, goal.Player), "minute", goal.Minute)...)
	}
	if facts.GoalsReversed > 0 {
		story.Body += lang.Choice(ctx, facts.GoalsReversed,
			" The video review took back :count goal.", " The video review took back :count goals.")
	}

	return story
}

func decisiveGoal(facts agents.Facts) (agents.Goal, bool) {
	for i := len(facts.Goals) - 1; i >= 0; i-- {
		if facts.Goals[i].Team == facts.Winner {
			return facts.Goals[i], true
		}
	}

	return agents.Goal{}, false
}
