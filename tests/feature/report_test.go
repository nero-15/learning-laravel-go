package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/aitest"
	"go.laravel.com/event"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/events"
	"app/models"
	"app/tests"
)

func TestTheNewsroomWritesInBothLanguagesWithoutAModel(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	match := kickedOffMatch(t, client)
	finishAndReport(t, client, match)

	report, err := model.Query[models.MatchReport]().WhereEq("match_id", match.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stories := report.Stories.V
	if report.Provider != "template" || stories.Japanese.Body == "" || stories.Japanese.Body == stories.English.Body {
		t.Errorf("the report is %+v", report)
	}
}

func TestTheReportSpeaksOfGoalsTakenBack(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	run, match := matchUnderReview(t, client)
	client.Post(reviewPath(match), url.Values{"decision": {"overturn"}}).AssertValid()
	run.Advance()
	finishAndReport(t, client, match)

	report, err := model.Query[models.MatchReport]().WhereEq("match_id", match.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if body := report.Stories.V.Japanese.Body; !strings.Contains(body, "1点が取り消された") {
		t.Errorf("the Japanese report is %q", body)
	}
}

func TestAModelMayWriteTheReport(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	fake := aitest.New(client).PreventStrayPrompts()
	fake.Respond(aitest.Structured(models.Stories{
		Japanese: models.Story{Headline: "見出し", Body: "本文"},
		English:  models.Story{Headline: "Headline", Body: "Body"},
	}))
	match := kickedOffMatch(t, client)

	finishAndReport(t, client, match)

	client.AssertDatabaseCount("match_reports", 1)
	report, err := model.Query[models.MatchReport]().First(client.Context())
	if err != nil || report.Stories.V.Japanese.Headline != "見出し" {
		t.Errorf("the report is %+v, %v", report, err)
	}
}

func finishAndReport(t *testing.T, client *laraveltest.Client, match models.Match) {
	t.Helper()

	if _, err := actions.FinishMatch(client.Context(), match.ID); err != nil {
		t.Fatal(err)
	}
	if err := event.Dispatch(client.Context(), events.MatchFinished{MatchID: match.ID}); err != nil {
		t.Fatal(err)
	}
}
