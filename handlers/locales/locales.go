package locales

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/locales"
)

type Choice struct {
	Locale string `json:"locale"`
}

func (f *Choice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Locale, rule.Required, rule.In(locales.Supported...)),
	)
}

func Update(r *web.Request) *web.Response {
	choice, err := r.Validate[Choice]()
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Put(locales.SessionKey, choice.Locale)

	return web.Back()
}
