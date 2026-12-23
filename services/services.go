package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	ViewCounts *ViewCounts
	Matchday   Matchday
}

// Matchday holds the settings of the cup itself.
type Matchday struct {
	SegmentSeconds int
	AutoStart      bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		ViewCounts: NewViewCounts(),
		Matchday: Matchday{
			SegmentSeconds: env.Int("MATCH_SEGMENT_SECONDS", 5),
			AutoStart:      env.Bool("AUTO_TOURNAMENT", true),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
