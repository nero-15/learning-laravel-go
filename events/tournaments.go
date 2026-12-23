package events

import "go.laravel.com/broadcast"

// BracketAdvanced signals that a tournament started, moved on, or ended.
type BracketAdvanced struct {
	TournamentID int64 `json:"tournament_id"`
}

func (BracketAdvanced) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("tournaments")}
}

type PredictionCast struct {
	TournamentID int64 `json:"tournament_id"`
}

func (PredictionCast) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("tournaments")}
}
