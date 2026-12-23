package listeners

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/events"
)

// WriteMatchReport is queued, so a slow model never holds up a match.
type WriteMatchReport struct {
	MatchID int64 `json:"match_id"`
}

func QueueMatchReport(e events.MatchFinished) WriteMatchReport {
	return WriteMatchReport{MatchID: e.MatchID}
}

func (WriteMatchReport) JobOptions() queue.Options {
	return queue.Options{
		Tries:     3,
		Backoff:   []time.Duration{5 * time.Second, 30 * time.Second},
		UniqueFor: 10 * time.Minute,
	}
}

func (j WriteMatchReport) UniqueID() string { return strconv.FormatInt(j.MatchID, 10) }

func (j WriteMatchReport) Handle(ctx context.Context) error {
	return actions.PublishReport(ctx, j.MatchID)
}
