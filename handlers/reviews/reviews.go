package reviews

import (
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/actions"
	"app/models"
	"app/workflows"
)

type NewReview struct {
	Decision models.Decision `json:"decision"`
}

func (f *NewReview) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In(models.Stand, models.Overturn)),
	)
}

// Store records the decision and wakes the match that waits for it.
func Store(r *web.Request) *web.Response {
	match, err := model.FromRoute[models.Match](r)
	if err != nil {
		return web.Fail(err)
	}
	seq, err := r.PathInt("seq")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewReview]()
	if err != nil {
		return web.Fail(err)
	}

	accepted, err := actions.DecideReview(r, match.ID, int(seq), form.Decision)
	if err != nil {
		return web.Fail(err)
	}
	if !accepted {
		return web.Invalid("decision", lang.Get(r, "The review is already closed."))
	}
	if _, err := workflow.Resume(r, workflows.ReviewOf(match.ID, int(seq)), form.Decision); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": lang.Get(r, "The referee has your decision."),
	})

	return web.Back()
}
