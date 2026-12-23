package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/events"
	"app/models"
	"app/sim"
)

// KickOffMatch hands the match to the workflow run that plays it.
func KickOffMatch(ctx context.Context, matchID int64, runID workflow.RunID) error {
	return advanceMatch(ctx, matchID, func(ctx context.Context, match *models.Match) ([]models.MatchEvent, error) {
		match.Status = models.MatchLive
		match.RunID = &runID

		return record(ctx, match, sim.Event{Kind: sim.KickOff})
	})
}

// PlaySegment records what the simulation decides for the nth five minutes and
// returns the goals the video referee should look at. Playing a segment twice
// records it once.
func PlaySegment(ctx context.Context, matchID int64, segment int) ([]int, error) {
	reviews := []int{}

	err := advanceMatch(ctx, matchID, func(ctx context.Context, match *models.Match) ([]models.MatchEvent, error) {
		played := match.Fixture().Segment(segment)
		for _, event := range played {
			if event.Tight {
				reviews = append(reviews, event.Seq)
			}
		}
		match.Minute = max(match.Minute, (segment+1)*sim.SegmentMinutes)

		return record(ctx, match, played...)
	})

	return reviews, err
}

// OpenReview starts the countdown for a decision on the goal.
func OpenReview(ctx context.Context, matchID int64, seq int, window time.Duration) error {
	return advanceMatch(ctx, matchID, func(ctx context.Context, match *models.Match) ([]models.MatchEvent, error) {
		match.ReviewSeq = &seq
		match.ReviewClosesAt = new(date.Now(ctx).Add(window))

		return nil, nil
	})
}

// DecideReview records the first decision on the goal while its review is
// open, and reports whether this one was it.
func DecideReview(ctx context.Context, matchID int64, seq int, decision models.Decision) (bool, error) {
	recorded, err := model.Query[models.Match]().
		WhereEq("id", matchID).
		WhereEq("review_seq", seq).
		WhereGt("review_closes_at", date.Now(ctx)).
		WhereNull("review_decision").
		Update(ctx, db.Values{"review_decision": decision})

	return recorded == 1, err
}

// CloseReview ends the review, and takes the goal back when it was overturned.
func CloseReview(ctx context.Context, matchID int64, seq int) error {
	return advanceMatch(ctx, matchID, func(ctx context.Context, match *models.Match) ([]models.MatchEvent, error) {
		overturned := match.ReviewDecision != nil && *match.ReviewDecision == models.Overturn
		match.ReviewSeq, match.ReviewClosesAt, match.ReviewDecision = nil, nil, nil
		if !overturned {
			return nil, nil
		}

		return disallow(ctx, match, seq)
	})
}

// FinishMatch blows the final whistle, settles a draw on penalties, and
// returns the winner.
func FinishMatch(ctx context.Context, matchID int64) (int64, error) {
	var winner int64

	err := advanceMatch(ctx, matchID, func(ctx context.Context, match *models.Match) ([]models.MatchEvent, error) {
		ending := []sim.Event{{Seq: sim.SeqAt(90, 5), Minute: 90, Kind: sim.FullTime}}

		homeWon := match.HomeScore > match.AwayScore
		if match.HomeScore == match.AwayScore {
			home, away := match.Fixture().Shootout()
			match.HomePenalties, match.AwayPenalties = &home, &away
			homeWon = home > away
			ending = append(ending, sim.Event{Seq: sim.SeqAt(90, 6), Minute: 90, Kind: sim.Shootout})
		}

		match.WinnerTeamID = match.AwayTeamID
		if homeWon {
			match.WinnerTeamID = match.HomeTeamID
		}
		match.Status = models.MatchFinished
		winner = *match.WinnerTeamID

		return record(ctx, match, ending...)
	})

	return winner, err
}

// advanceMatch changes a match in one transaction: it locks the row, applies
// the change, counts the score again from the recorded goals, and broadcasts
// the result once the transaction commits.
func advanceMatch(
	ctx context.Context,
	matchID int64,
	change func(ctx context.Context, match *models.Match) ([]models.MatchEvent, error),
) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		match, err := model.Query[models.Match]().
			With("tournament", "home", "away").
			LockForUpdate().
			Find(ctx, matchID)
		if err != nil {
			return err
		}

		recorded, err := change(ctx, &match)
		if err != nil {
			return err
		}
		if match.HomeScore, match.AwayScore, err = countGoals(ctx, match); err != nil {
			return err
		}
		if err := model.Save(ctx, &match); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.MatchAdvanced{
			MatchID: match.ID,
			Score:   events.ScoreOf(match),
			Events:  recorded,
		})
	})
}

func record(ctx context.Context, match *models.Match, played ...sim.Event) ([]models.MatchEvent, error) {
	recorded := make([]models.MatchEvent, len(played))
	rows := make([]db.Values, len(played))
	now := date.Now(ctx)

	for i, event := range played {
		recorded[i] = models.MatchEvent{
			MatchID: match.ID,
			Seq:     event.Seq,
			Minute:  event.Minute,
			Kind:    event.Kind,
			TeamID:  match.TeamID(event.Side),
			Player:  event.Player,
		}
		rows[i] = db.Values{
			"match_id":   match.ID,
			"seq":        event.Seq,
			"minute":     event.Minute,
			"kind":       event.Kind,
			"team_id":    match.TeamID(event.Side),
			"player":     event.Player,
			"created_at": now,
			"updated_at": now,
		}
	}
	if len(rows) == 0 {
		return recorded, nil
	}

	_, err := db.Table("match_events").InsertOrIgnore(ctx, rows...)

	return recorded, err
}

func disallow(ctx context.Context, match *models.Match, seq int) ([]models.MatchEvent, error) {
	goal, err := model.Query[models.MatchEvent]().
		WhereEq("match_id", match.ID).
		WhereEq("seq", seq).
		WhereEq("kind", sim.Goal).
		Sole(ctx)
	if err != nil {
		return nil, err
	}
	if err := model.Update(ctx, &goal, db.Values{"disallowed": true}); err != nil {
		return nil, err
	}

	side := sim.Away
	if *goal.TeamID == *match.HomeTeamID {
		side = sim.Home
	}
	ruling, err := record(ctx, match, sim.Event{
		Seq:    seq + 1,
		Minute: goal.Minute,
		Kind:   sim.Disallowed,
		Side:   side,
		Player: goal.Player,
	})

	return append(ruling, goal), err
}

func countGoals(ctx context.Context, match models.Match) (home, away int, err error) {
	scorers, err := model.Query[models.MatchEvent]().
		WhereEq("match_id", match.ID).
		WhereEq("kind", sim.Goal).
		WhereEq("disallowed", false).
		Pluck[int64](ctx, "team_id")
	if err != nil {
		return 0, 0, err
	}

	for _, teamID := range scorers {
		if teamID == *match.HomeTeamID {
			home++
		} else {
			away++
		}
	}

	return home, away, nil
}
