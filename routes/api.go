package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/scoreboard"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(middleware.ThrottlePerMinute(60)).Group(func(route *routing.Router) {
		route.Get("/version", version)
		route.Get("/scoreboard", scoreboard.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
