package workflows

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/actions"
	"app/events"
	"app/features"
	"app/models"
	"app/sim"
)

const ReviewWindow = 12 * time.Second

// PlayMatch plays one match from kick-off to the final whistle. It sleeps
// between segments, so no worker is held while the clock runs, and a worker
// that dies leaves a run that another one continues.
type PlayMatch struct {
	MatchID        int64 `json:"match_id"`
	TournamentID   int64 `json:"tournament_id"`
	SegmentSeconds int   `json:"segment_seconds"`
}

func (p PlayMatch) Handle(run *workflow.Run) (Result, error) {
	videoReview, err := run.Step("kick off", p.kickOff(run.ID()))
	if err != nil {
		return Result{}, err
	}

	for segment := range sim.Segments {
		clock := time.Duration(p.SegmentSeconds) * time.Second
		if err := run.Sleep(clock, workflow.Named(fmt.Sprintf("clock %d", segment))); err != nil {
			return Result{}, err
		}

		tightGoals, err := run.Step(fmt.Sprintf("play segment %d", segment), p.play(segment))
		if err != nil {
			return Result{}, err
		}
		if !videoReview {
			continue
		}
		for _, seq := range tightGoals {
			if err := p.review(run, seq); err != nil {
				return Result{}, err
			}
		}
	}

	result, err := run.Step("full time", p.fullTime)
	if err != nil {
		return Result{}, err
	}

	if err := run.Do("call the newsroom", p.callNewsroom); err != nil {
		return Result{}, err
	}

	return result, run.Do("report result", p.report(result),
		workflow.Tries(10), workflow.Backoff(2*time.Second, 10*time.Second))
}

// review waits for a person to rule on a tight goal. The goal stands when
// nobody decides in time.
func (p PlayMatch) review(run *workflow.Run, seq int) error {
	err := run.Do(fmt.Sprintf("open review %d", seq), func(ctx context.Context) error {
		return actions.OpenReview(ctx, p.MatchID, seq, ReviewWindow)
	})
	if err != nil {
		return err
	}

	if _, _, err := run.WaitWithin(ReviewOf(p.MatchID, seq), ReviewWindow); err != nil {
		return err
	}

	return run.Do(fmt.Sprintf("close review %d", seq), func(ctx context.Context) error {
		return actions.CloseReview(ctx, p.MatchID, seq)
	})
}

func (p PlayMatch) kickOff(runID workflow.RunID) func(context.Context) (bool, error) {
	return func(ctx context.Context) (bool, error) {
		if err := actions.KickOffMatch(ctx, p.MatchID, runID); err != nil {
			return false, err
		}

		return feature.Active(ctx, features.VideoReview)
	}
}

func (p PlayMatch) play(segment int) func(context.Context) ([]int, error) {
	return func(ctx context.Context) ([]int, error) {
		return actions.PlaySegment(ctx, p.MatchID, segment)
	}
}

func (p PlayMatch) fullTime(ctx context.Context) (Result, error) {
	winner, err := actions.FinishMatch(ctx, p.MatchID)

	return Result{MatchID: p.MatchID, WinnerTeamID: winner}, err
}

// callNewsroom is a step of its own, so a queue that refuses the job is
// asked again.
func (p PlayMatch) callNewsroom(ctx context.Context) error {
	return event.Dispatch(ctx, events.MatchFinished{MatchID: p.MatchID})
}

func (p PlayMatch) report(result Result) func(context.Context) error {
	return func(ctx context.Context) error {
		resumed, err := workflow.Resume(ctx, ResultsOf(p.TournamentID), result)
		if err != nil || resumed != workflow.ResumeNotFound {
			return err
		}

		tournament, err := model.Find[models.Tournament](ctx, p.TournamentID)
		if err != nil {
			return err
		}
		if tournament.Status == models.TournamentLive {
			return errors.New("the tournament isn't waiting for results yet")
		}

		return nil
	}
}
