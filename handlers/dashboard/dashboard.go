package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/tournaments"
	"app/models"
)

// Show follows the latest tournament, whichever that is when a prop refreshes.
func Show(r *web.Request) *web.Response {
	latest := model.Query[models.Tournament]().Latest("id")

	if _, err := latest.First(r); db.IsNotFound(err) {
		return inertia.Render("Dashboard", tournaments.EmptyBoard())
	} else if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", tournaments.Board(r, latest))
}
