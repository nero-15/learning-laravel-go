package tournamentexports

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show downloads every event of a tournament as CSV, one row at a time.
func Show(r *web.Request) *web.Response {
	tournament, err := model.FromRoute[models.Tournament](r)
	if err != nil {
		return web.Fail(err)
	}

	matches, err := model.Query[models.Match]().
		With("home", "away").
		WithWhere("events", func(q *model.Builder[models.MatchEvent]) *model.Builder[models.MatchEvent] {
			return q.OrderBy("seq")
		}).
		WhereEq("tournament_id", tournament.ID).
		WhereNotNull("home_team_id").
		WhereNotNull("away_team_id").
		OrderBy("round").OrderBy("slot").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamDownload(fmt.Sprintf("tournament-%d.csv", tournament.ID), func(w io.Writer) error {
		rows := csv.NewWriter(w)
		if err := rows.Write([]string{"round", "home", "away", "minute", "event", "team", "player", "disallowed"}); err != nil {
			return err
		}
		for _, match := range matches {
			for _, event := range match.Events {
				if err := rows.Write(row(match, event)); err != nil {
					return err
				}
			}
		}
		rows.Flush()

		return rows.Error()
	})
}

func row(match models.Match, event models.MatchEvent) []string {
	team := ""
	if event.TeamID != nil {
		team = match.Away.Name
		if *event.TeamID == match.Home.ID {
			team = match.Home.Name
		}
	}

	return []string{
		strconv.Itoa(match.Round), match.Home.Name, match.Away.Name,
		strconv.Itoa(event.Minute), string(event.Kind), team, event.Player,
		strconv.FormatBool(event.Disallowed),
	}
}
