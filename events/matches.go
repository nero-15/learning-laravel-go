package events

import (
	"fmt"
	"time"

	"go.laravel.com/broadcast"

	"app/models"
)

// Score is the part of a match that changes while it's played.
type Score struct {
	Home           int                `json:"home"`
	Away           int                `json:"away"`
	HomePenalties  *int               `json:"home_penalties"`
	AwayPenalties  *int               `json:"away_penalties"`
	Minute         int                `json:"minute"`
	Status         models.MatchStatus `json:"status"`
	ReviewSeq      *int               `json:"review_seq"`
	ReviewClosesAt *time.Time         `json:"review_closes_at"`
}

func ScoreOf(match models.Match) Score {
	return Score{
		Home:           match.HomeScore,
		Away:           match.AwayScore,
		HomePenalties:  match.HomePenalties,
		AwayPenalties:  match.AwayPenalties,
		Minute:         match.Minute,
		Status:         match.Status,
		ReviewSeq:      match.ReviewSeq,
		ReviewClosesAt: match.ReviewClosesAt,
	}
}

// MatchAdvanced carries everything the open pages need, so none of them has to
// ask the server for the new score.
type MatchAdvanced struct {
	MatchID int64               `json:"match_id"`
	Score   Score               `json:"score"`
	Events  []models.MatchEvent `json:"events"`
}

func (e MatchAdvanced) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("matches"), MatchChannel(e.MatchID)}
}

func (e MatchAdvanced) BroadcastProps() any {
	return map[string]any{"score": e.Score}
}

// BroadcastNow keeps a match's broadcasts in the order they happened, which
// several queue workers would not. The database commit comes first, so an
// unreachable Reverb server is reported and the match goes on.
func (MatchAdvanced) BroadcastNow() bool { return true }

// MatchFinished tells the newsroom to write its report.
type MatchFinished struct {
	MatchID int64
}

type MatchReportPublished struct {
	MatchID int64 `json:"match_id"`
}

func (e MatchReportPublished) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{MatchChannel(e.MatchID)}
}

func MatchChannel(matchID int64) broadcast.Channel {
	return broadcast.Public(fmt.Sprintf("matches.%d", matchID))
}
