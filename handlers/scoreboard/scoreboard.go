package scoreboard

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show lists the matches being played, for clients without the web pages.
func Show(r *web.Request) *web.Response {
	matches, err := model.Query[models.Match]().
		With("home", "away").
		WhereEq("status", models.MatchLive).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"matches": matches})
}
