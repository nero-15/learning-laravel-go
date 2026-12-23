package feature_test

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/workflow"
	"go.laravel.com/workflowtest"

	"app/actions"
	"app/events"
	"app/features"
	"app/models"
	"app/sim"
	"app/tests"
	"app/workflows"
)

// playTournament runs a whole tournament by moving the clock.
func playTournament(t *testing.T, client *laraveltest.Client, seed int64) models.Tournament {
	t.Helper()

	run := workflowtest.Start(client, workflows.RunTournament{Seed: seed, SegmentSeconds: 5})
	for range 200 {
		if run.Advance().Info().Status == workflow.Completed {
			tournament, err := model.Query[models.Tournament]().Latest("id").First(client.Context())
			if err != nil {
				t.Fatal(err)
			}

			return tournament
		}
		client.Travel(15 * time.Second)
		client.Command("workflow:recover").AssertSuccessful()
	}
	t.Fatalf("the tournament never ended:\n%s", run)

	return models.Tournament{}
}

func TestATournamentPlaysToItsChampion(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	tournament := playTournament(t, client, 42)

	if tournament.Status != models.TournamentFinished || tournament.ChampionTeamID == nil {
		t.Fatalf("the tournament ended as %s with champion %v", tournament.Status, tournament.ChampionTeamID)
	}
	problems, err := actions.VerifyTournament(client.Context(), tournament.ID)
	if err != nil || len(problems) > 0 {
		t.Errorf("verification failed: %v %v", problems, err)
	}
	client.AssertDatabaseCount("match_reports", 7)
	client.Command("matchday:verify " + strconv.FormatInt(tournament.ID, 10)).AssertSuccessful()
}

func TestVerificationNoticesALostEvent(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	tournament := playTournament(t, client, 7)

	goal, err := model.Query[models.MatchEvent]().WhereEq("kind", sim.Goal).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Delete(client.Context(), &goal); err != nil {
		t.Fatal(err)
	}

	client.Command("matchday:verify " + strconv.FormatInt(tournament.ID, 10)).AssertExitCode(3)
}

func TestVisitorsCanStartOneTournamentAtATime(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Post("/tournaments", url.Values{"seed": {"42"}}).AssertRedirect("/")
	client.AssertDatabaseHas("tournaments", map[string]any{"seed": 42, "status": "live"})
	client.AssertDatabaseCount("matches", 7)

	client.Post("/tournaments", nil).AssertInvalidMessage("seed", "進行中")
	client.AssertDatabaseCount("tournaments", 1)
}

func TestALostRunEndsTheWholeTournament(t *testing.T) {
	t.Parallel()

	for name, workflowName := range map[string]string{
		"the tournament": "workflows.RunTournament",
		"a match":        "workflows.PlayMatch",
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			client.Post("/tournaments", nil)

			lost := runsOf(t, client, workflowName)[0]
			if _, err := workflow.Cancel(client.Context(), lost.ID, "rain"); err != nil {
				t.Fatal(err)
			}

			client.AssertDatabaseHas("tournaments", map[string]any{"status": "abandoned"})
			for _, run := range append(runsOf(t, client, "workflows.PlayMatch"), runsOf(t, client, "workflows.RunTournament")...) {
				if run.Status != workflow.Cancelled {
					t.Errorf("%s is still %s", run.Workflow, run.Status)
				}
			}
			client.Post("/tournaments", nil).AssertValid()
		})
	}
}

func runsOf(t *testing.T, client *laraveltest.Client, name string) []workflow.RunSummary {
	t.Helper()

	all, err := workflow.Runs(client.Context(), workflow.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	runs := slices.DeleteFunc(all, func(run workflow.RunSummary) bool { return !strings.HasSuffix(run.Workflow, name) })
	if len(runs) == 0 {
		t.Fatalf("no run of %s", name)
	}

	return runs
}

func TestPlayingASegmentTwiceRecordsItOnce(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	match := kickedOffMatch(t, client)
	broadcasts := broadcasttest.New(client)

	for range 2 {
		for segment := range sim.Segments {
			if _, err := actions.PlaySegment(client.Context(), match.ID, segment); err != nil {
				t.Fatal(err)
			}
		}
	}

	want := 1
	for segment := range sim.Segments {
		want += len(match.Fixture().Segment(segment))
	}
	client.AssertDatabaseCount("match_events", want)
	broadcasts.AssertBroadcasted(func(e events.MatchAdvanced, _ broadcasttest.Broadcast) bool {
		return e.MatchID == match.ID && e.Score.Minute == 90
	})
}

func TestWithoutVideoReviewNoMatchWaits(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	feature.Fake(client.Context(), features.VideoReview, false)

	playTournament(t, client, tightSeed(t))

	client.AssertDatabaseMissing("match_events", map[string]any{"kind": "disallowed"})
}

// kickedOffMatch creates a tournament and starts its first match by hand.
func kickedOffMatch(t *testing.T, client *laraveltest.Client) models.Match {
	t.Helper()
	ctx := client.Context()

	tournament, err := actions.DrawTournament(ctx, workflow.RunID(t.Name()[:min(36, len(t.Name()))]), tightSeed(t), 5)
	if err != nil {
		t.Fatal(err)
	}
	match, err := model.Query[models.Match]().
		With("tournament", "home", "away").
		WhereEq("tournament_id", tournament.ID).
		OrderBy("round").OrderBy("slot").
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.KickOffMatch(ctx, match.ID, "match-run"); err != nil {
		t.Fatal(err)
	}

	return match
}

// tightSeed finds a seed whose first match has a goal worth reviewing.
func tightSeed(t *testing.T) int64 {
	t.Helper()
	for seed := range int64(1000) {
		teams := sim.Draw(seed)
		opener := sim.Fixture{Seed: seed, Round: 1, Slot: 0, Home: teams[0], Away: teams[1]}
		for _, goal := range opener.Goals() {
			if goal.Tight {
				return seed
			}
		}
	}
	t.Fatal("no seed has a tight goal")

	return 0
}
