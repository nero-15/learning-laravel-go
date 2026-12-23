package models

import (
	"time"

	"go.laravel.com/model"
)

// Prediction is an anonymous visitor's pick for the champion.
type Prediction struct {
	model.Model

	ID           int64     `json:"-"`
	TournamentID int64     `json:"-"`
	Visitor      string    `json:"-"`
	TeamID       int64     `json:"team_id"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}
