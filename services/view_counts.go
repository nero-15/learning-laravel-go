package services

import (
	"context"
	"sync"

	"go.laravel.com/db"
)

// ViewCounts counts page views in memory and adds them to the database in one
// write. A crash loses the views since the last flush.
type ViewCounts struct {
	mu      sync.Mutex
	pending map[int64]int64
}

func NewViewCounts() *ViewCounts {
	return &ViewCounts{pending: map[int64]int64{}}
}

func (v *ViewCounts) Add(matchID int64) {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.pending[matchID]++
}

func (v *ViewCounts) Flush(ctx context.Context) error {
	counted := v.take()
	if len(counted) == 0 {
		return nil
	}

	rows := make([]db.Values, 0, len(counted))
	for matchID, views := range counted {
		rows = append(rows, db.Values{"match_id": matchID, "views": views})
	}

	_, err := db.Table("view_counts").UpsertSet(ctx, rows, []string{"match_id"},
		db.Values{"views": db.Raw("view_counts.views + ?", db.Excluded("views"))})
	if err != nil {
		v.restore(counted)
	}

	return err
}

func (v *ViewCounts) take() map[int64]int64 {
	v.mu.Lock()
	defer v.mu.Unlock()

	counted := v.pending
	v.pending = map[int64]int64{}

	return counted
}

func (v *ViewCounts) restore(counted map[int64]int64) {
	v.mu.Lock()
	defer v.mu.Unlock()

	for matchID, views := range counted {
		v.pending[matchID] += views
	}
}
