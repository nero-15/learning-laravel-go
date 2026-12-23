package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.ListenQueued(QueueMatchReport),
	laravel.Listen(AbandonFailedRun),
	laravel.Listen(AbandonCancelledRun),
}
