package bootstrap

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	framework "go.laravel.com/lang"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/features"
	"app/jobs"
	"app/lang"
	"app/listeners"
	"app/locales"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/newsroom"
	"app/workflows"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.AI.Default = env.String("AI_PROVIDER", newsroom.ProviderName)
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(web.MiddlewareFunc(locales.Choose))

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views:        resources.Views,
		Translations: lang.Files,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Workflows: workflows.All,
		Features:  features.All,

		AIProviders: map[string]ai.TextProvider{newsroom.ProviderName: newsroom.Template{}},

		Ticks: []laravel.Tick{{
			Name:          "flush-view-counts",
			Every:         10 * time.Second,
			When:          func(host laravel.Host) bool { return host.IsServer() },
			Run:           flushViewCounts,
			RunOnShutdown: true,
		}},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"locale": framework.Locale(r),
		"status": r.Session().Get("status"),
	}, nil
}

func flushViewCounts(ctx context.Context) error {
	return services.From(ctx).ViewCounts.Flush(ctx)
}
