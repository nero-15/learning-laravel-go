package runs

import (
	"context"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/task"
	"go.laravel.com/web"
	"go.laravel.com/workflow"
)

const (
	shown    = 8
	parallel = 4
)

// Run leaves out the errors and values of a workflow run, which may hold
// details that visitors shouldn't read.
type Run struct {
	ID         workflow.RunID  `json:"id"`
	Workflow   string          `json:"workflow"`
	Status     workflow.Status `json:"status"`
	MatchID    string          `json:"match_id"`
	CreatedAt  time.Time       `json:"created_at"`
	FinishedAt time.Time       `json:"finished_at,omitzero"`
	Steps      []Step          `json:"steps"`
}

type Step struct {
	Kind       workflow.Kind   `json:"kind"`
	Name       string          `json:"name"`
	Status     workflow.Status `json:"status"`
	Tries      int             `json:"tries"`
	WakeAt     time.Time       `json:"wake_at,omitzero"`
	StartedAt  time.Time       `json:"started_at"`
	FinishedAt time.Time       `json:"finished_at,omitzero"`
}

// Index shows the workflow runs behind the matches, newest first.
func Index(r *web.Request) *web.Response {
	summaries, err := workflow.Runs(r, workflow.Filter{Limit: shown})
	if err != nil {
		return web.Fail(err)
	}

	runs, err := task.Map(r, summaries, parallel, func(ctx context.Context, summary workflow.RunSummary) (Run, error) {
		run, _, err := workflow.Find(ctx, summary.ID)

		return present(run), err
	})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Runs/Index", inertia.Props{"runs": runs})
}

func present(run workflow.RunInfo) Run {
	steps := make([]Step, len(run.Steps))
	for i, step := range run.Steps {
		steps[i] = Step{
			Kind:       step.Kind,
			Name:       step.Name,
			Status:     step.Status,
			Tries:      step.Tries,
			WakeAt:     step.WakeAt,
			StartedAt:  step.StartedAt,
			FinishedAt: step.FinishedAt,
		}
	}

	return Run{
		ID:         run.ID,
		Workflow:   run.Workflow,
		Status:     run.Status,
		MatchID:    run.Attributes["match"],
		CreatedAt:  run.CreatedAt,
		FinishedAt: run.FinishedAt,
		Steps:      steps,
	}
}
