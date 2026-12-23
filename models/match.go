package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/sim"
)

type MatchStatus string

const (
	MatchScheduled MatchStatus = "scheduled"
	MatchLive      MatchStatus = "live"
	MatchFinished  MatchStatus = "finished"
)

// Decision is the ruling on a goal under review.
type Decision string

const (
	Stand    Decision = "stand"
	Overturn Decision = "overturn"
)

type Match struct {
	model.Model

	ID             int64           `json:"id"`
	TournamentID   int64           `json:"tournament_id"`
	Round          int             `json:"round"`
	Slot           int             `json:"slot"`
	HomeTeamID     *int64          `json:"home_team_id"`
	AwayTeamID     *int64          `json:"away_team_id"`
	HomeScore      int             `json:"home_score"`
	AwayScore      int             `json:"away_score"`
	HomePenalties  *int            `json:"home_penalties"`
	AwayPenalties  *int            `json:"away_penalties"`
	Minute         int             `json:"minute"`
	Status         MatchStatus     `json:"status"`
	WinnerTeamID   *int64          `json:"winner_team_id"`
	RunID          *workflow.RunID `json:"-"`
	ReviewSeq      *int            `json:"review_seq"`
	ReviewClosesAt *time.Time      `json:"review_closes_at"`
	ReviewDecision *Decision       `json:"-"`
	CreatedAt      time.Time       `json:"-"`
	UpdatedAt      time.Time       `json:"-"`

	Tournament *Tournament  `json:"tournament,omitzero" model:"belongs_to"`
	Home       *Team        `json:"home,omitzero" model:"belongs_to,foreign_key=home_team_id"`
	Away       *Team        `json:"away,omitzero" model:"belongs_to,foreign_key=away_team_id"`
	Events     []MatchEvent `json:"-" model:"has_many"`
	Report     *MatchReport `json:"-" model:"has_one"`
}

// Fixture is the simulated match behind this one. Load the tournament, home,
// and away relationships first.
func (m Match) Fixture() sim.Fixture {
	return sim.Fixture{
		Seed:  m.Tournament.Seed,
		Round: m.Round,
		Slot:  m.Slot,
		Home:  m.Home.sim(),
		Away:  m.Away.sim(),
	}
}

func (m Match) TeamID(side sim.Side) *int64 {
	switch side {
	case sim.Home:
		return m.HomeTeamID
	case sim.Away:
		return m.AwayTeamID
	default:
		return nil
	}
}

type MatchEvent struct {
	model.Model

	ID         int64     `json:"-"`
	MatchID    int64     `json:"match_id"`
	Seq        int       `json:"seq"`
	Minute     int       `json:"minute"`
	Kind       sim.Kind  `json:"kind"`
	TeamID     *int64    `json:"team_id"`
	Player     string    `json:"player"`
	Disallowed bool      `json:"disallowed"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`
}

// Story is one language's text of a match report.
type Story struct {
	Headline string `json:"headline" description:"A newspaper headline of at most 40 characters"`
	Body     string `json:"body" description:"Two or three sentences about how the match was decided"`
}

type Stories struct {
	Japanese Story `json:"ja" description:"The report in Japanese"`
	English  Story `json:"en" description:"The report in English"`
}

type MatchReport struct {
	model.Model

	ID        int64            `json:"-"`
	MatchID   int64            `json:"-"`
	Stories   db.JSON[Stories] `json:"stories"`
	Provider  string           `json:"provider"`
	ModelName string           `json:"model"`
	CreatedAt time.Time        `json:"-"`
	UpdatedAt time.Time        `json:"-"`
}
