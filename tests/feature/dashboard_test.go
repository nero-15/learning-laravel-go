package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions"
	"app/features"
	"app/models"
	"app/tests"
)

func TestTheDashboardWaitsForTheFirstTournament(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Dashboard").AssertProp("tournament", nil)
}

func TestTheDashboardFollowsTheLatestTournament(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	kickedOffMatch(t, client)

	client.Get("/").AssertOK().
		AssertInertia("Dashboard").
		AssertPropCount("tournament.matches", 7).
		AssertPropCount("tournament.teams", 8).
		AssertProp("tournament.matches.0.status", "live").
		AssertPropMissing("tournament.teams.0.squad").
		AssertPropCount("feed", 1).
		AssertDeferred("scorers")
}

func TestTheFeedLeavesOutEarlierTournaments(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	kickedOffMatch(t, client)

	if _, err := actions.DrawTournament(client.Context(), "the-next-run", 7, 5); err != nil {
		t.Fatal(err)
	}

	client.Get("/").AssertProp("tournament.seed", 7).AssertPropCount("feed", 0)
}

func TestEveryPageRenders(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	match := kickedOffMatch(t, client)

	client.Get("/tournaments").AssertOK().AssertInertia("Tournaments/Index").AssertPropCount("tournaments.data", 1)
	client.Get(fmt.Sprintf("/tournaments/%d", match.TournamentID)).AssertOK().AssertInertia("Tournaments/Show")
	client.Get(fmt.Sprintf("/matches/%d", match.ID)).AssertOK().
		AssertInertia("Matches/Show").
		AssertProp("score.status", "live").
		AssertProp("report", nil)
	client.Get("/matches/999999").AssertNotFound()
	client.GetJSON("/api/scoreboard").AssertOK()
}

func TestTheStageShowsRunningWorkflows(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	client.Post("/tournaments", url.Values{"seed": {"42"}})

	client.Get("/runs").AssertOK().AssertInertia("Runs/Index").AssertPropCount("runs", 5)
}

func TestVisitorsPredictTheChampionOnce(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	feature.Fake(client.Context(), features.VideoReview, false)
	match := kickedOffMatch(t, client)
	path := fmt.Sprintf("/tournaments/%d/predictions", match.TournamentID)

	client.Post(path, url.Values{"team_id": {fmt.Sprint(*match.HomeTeamID)}}).AssertValid()
	client.Post(path, url.Values{"team_id": {fmt.Sprint(*match.AwayTeamID)}}).AssertValid()

	client.AssertDatabaseCount("predictions", 1)
	client.Get("/").AssertProp("predictions.mine", *match.AwayTeamID)
	client.Post(path, url.Values{"team_id": {"999999"}}).AssertInvalid("team_id")
}

func TestPredictionsCloseAtTheSemiFinals(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	tournament := playTournament(t, client, 42)

	client.Post(fmt.Sprintf("/tournaments/%d/predictions", tournament.ID), url.Values{
		"team_id": {fmt.Sprint(*tournament.ChampionTeamID)},
	}).AssertInvalidMessage("team_id", "準決勝")
}

func TestViewsReachTheDatabaseOnTheNextTick(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	match := kickedOffMatch(t, client)
	path := fmt.Sprintf("/matches/%d", match.ID)

	client.Get(path)
	client.Get(path)
	client.WithHeader("Purpose", "prefetch").Get(path)
	client.AssertDatabaseCount("view_counts", 0)

	for range 2 {
		if err := client.Tick("flush-view-counts"); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseHas("view_counts", map[string]any{"match_id": match.ID, "views": 2})
}

func TestVisitorsChooseTheirLanguage(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.WithHeader("Accept-Language", "ja").Get("/").AssertProp("locale", "ja")
	client.WithHeader("Accept-Language", "en-US").Get("/").AssertProp("locale", "en")

	client.Put("/locale", url.Values{"locale": {"en"}}).AssertValid()
	client.WithHeader("Accept-Language", "ja").Get("/").AssertProp("locale", "en")
	client.Put("/locale", url.Values{"locale": {"xx"}}).AssertInvalid("locale")
}

func TestATournamentDownloadsAsCSV(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	tournament := playTournament(t, client, 42)
	recorded, err := model.Query[models.MatchEvent]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	res := client.Get(fmt.Sprintf("/tournaments/%d/events.csv", tournament.ID)).AssertOK()

	if lines := strings.Count(string(res.Body), "\n"); lines != recorded+1 {
		t.Errorf("the CSV has %d lines, want %d events and a header", lines, recorded)
	}
}
