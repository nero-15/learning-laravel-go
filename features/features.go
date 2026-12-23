package features

import (
	"context"

	"go.laravel.com/feature"
)

// VideoReview sends tight goals to the visitors for a decision.
var VideoReview = feature.Define("video_review", func(context.Context, feature.Global) (bool, error) {
	return true, nil
})

var All = []feature.Definition{VideoReview}
