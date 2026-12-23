package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/sim"
)

type TournamentStatus string

const (
	TournamentLive      TournamentStatus = "live"
	TournamentFinished  TournamentStatus = "finished"
	TournamentAbandoned TournamentStatus = "abandoned"
)

type Tournament struct {
	model.Model

	ID             int64            `json:"id"`
	Seed           int64            `json:"seed"`
	Status         TournamentStatus `json:"status"`
	SegmentSeconds int              `json:"segment_seconds"`
	RunID          workflow.RunID   `json:"-"`
	ChampionTeamID *int64           `json:"champion_team_id"`
	FinishedAt     *time.Time       `json:"finished_at"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"-"`

	Teams    []Team  `json:"teams,omitzero" model:"has_many"`
	Matches  []Match `json:"matches,omitzero" model:"has_many"`
	Champion *Team   `json:"champion,omitzero" model:"belongs_to,foreign_key=champion_team_id"`
}

// WithBracket loads what the bracket shows.
func WithBracket(q *model.Builder[Tournament]) *model.Builder[Tournament] {
	return q.
		With("teams", "champion").
		WithWhere("matches", func(q *model.Builder[Match]) *model.Builder[Match] {
			return q.OrderBy("round").OrderBy("slot")
		})
}

// OpenForPredictions reports whether visitors may still pick the champion.
func (t Tournament) OpenForPredictions() bool {
	if t.Status != TournamentLive {
		return false
	}
	for _, match := range t.Matches {
		if match.Round > 1 && match.Status != MatchScheduled {
			return false
		}
	}

	return true
}

type Team struct {
	model.Model

	ID           int64             `json:"id"`
	TournamentID int64             `json:"-"`
	Name         string            `json:"name"`
	Short        string            `json:"short"`
	Color        int               `json:"color"`
	Strength     int               `json:"strength"`
	Squad        db.JSON[[]string] `json:"-"`
	CreatedAt    time.Time         `json:"-"`
	UpdatedAt    time.Time         `json:"-"`
}

func (t Team) sim() sim.Team {
	return sim.Team{Name: t.Name, Short: t.Short, Color: t.Color, Strength: t.Strength, Squad: t.Squad.V}
}
