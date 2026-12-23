package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/models"
	"app/tests"
	"app/workflows"
)

// matchUnderReview plays until the video referee is asked about a goal.
func matchUnderReview(t *testing.T, client *laraveltest.Client) (*workflowtest.Run, models.Match) {
	t.Helper()
	match := kickedOffMatch(t, client)
	run := workflowtest.Start(client, workflows.PlayMatch{
		MatchID: match.ID, TournamentID: match.TournamentID, SegmentSeconds: 5,
	})

	for range 20 {
		current, err := model.Find[models.Match](client.Context(), match.ID)
		if err != nil {
			t.Fatal(err)
		}
		if current.ReviewSeq != nil {
			run.AssertWaitingFor(workflows.ReviewOf(match.ID, *current.ReviewSeq))

			return run, current
		}
		client.Travel(5 * time.Second)
		run.Advance()
	}
	t.Fatal("no goal was reviewed")

	return nil, models.Match{}
}

func reviewPath(match models.Match) string {
	return fmt.Sprintf("/matches/%d/reviews/%d", match.ID, *match.ReviewSeq)
}

func TestOverturningAGoalTakesItOffTheScore(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	run, match := matchUnderReview(t, client)

	client.Post(reviewPath(match), url.Values{"decision": {"overturn"}}).AssertRedirect("/").AssertValid()
	run.Advance()

	after := match
	client.Refresh(&after)
	if got, want := after.HomeScore+after.AwayScore, match.HomeScore+match.AwayScore-1; got != want {
		t.Errorf("%d goals count after the review, want %d", got, want)
	}
	if after.ReviewSeq != nil {
		t.Error("the review is still open")
	}
	client.AssertDatabaseHas("match_events", map[string]any{"match_id": match.ID, "kind": "disallowed"})
}

func TestAGoalStandsWhenNobodyDecides(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	run, match := matchUnderReview(t, client)

	client.Travel(workflows.ReviewWindow + time.Second)
	run.Advance()

	after := match
	client.Refresh(&after)
	if after.HomeScore != match.HomeScore || after.AwayScore != match.AwayScore || after.ReviewSeq != nil {
		t.Errorf("the match changed to %+v", after)
	}
	client.Post(reviewPath(match), url.Values{"decision": {"overturn"}}).AssertInvalidMessage("decision", "締め切")
}

func TestOnlyTheFirstDecisionCounts(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	run, match := matchUnderReview(t, client)

	client.Post(reviewPath(match), url.Values{"decision": {"stand"}}).AssertValid()
	client.Post(reviewPath(match), url.Values{"decision": {"overturn"}}).AssertInvalid("decision")
	run.Advance()

	client.AssertDatabaseMissing("match_events", map[string]any{"kind": "disallowed"})
}

func TestADecisionIsStandOrOverturn(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	_, match := matchUnderReview(t, client)

	client.Post(reviewPath(match), url.Values{"decision": {"replay"}}).AssertInvalid("decision")
}
