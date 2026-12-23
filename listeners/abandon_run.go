package listeners

import (
	"context"

	"go.laravel.com/workflow"

	"app/actions"
)

func AbandonFailedRun(ctx context.Context, e workflow.RunFailed) error {
	return actions.AbandonRun(ctx, e.RunID, "part of the tournament failed")
}

func AbandonCancelledRun(ctx context.Context, e workflow.RunCancelled) error {
	return actions.AbandonRun(ctx, e.RunID, e.Reason)
}
