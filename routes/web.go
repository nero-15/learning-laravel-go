package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/locales"
	"app/handlers/matches"
	"app/handlers/predictions"
	"app/handlers/reviews"
	"app/handlers/runs"
	"app/handlers/tournamentexports"
	"app/handlers/tournaments"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", dashboard.Show)
	route.Get("/tournaments", tournaments.Index).Name("tournaments.index")
	route.Get("/tournaments/{tournament}", tournaments.Show).Name("tournaments.show")
	route.Get("/tournaments/{tournament}/events.csv", tournamentexports.Show).Name("tournaments.export")
	route.Get("/matches/{match}", matches.Show).Name("matches.show")
	route.Get("/runs", runs.Index).Name("runs.index")
	route.Get("/welcome", welcome.Show)

	route.Post("/tournaments", tournaments.Store).
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("tournaments"))
	route.Post("/tournaments/{tournament}/predictions", predictions.Store).
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("predictions"))
	route.Post("/matches/{match}/reviews/{seq}", reviews.Store).
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("reviews"))
	route.Put("/locale", locales.Update).
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("locale"))

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
