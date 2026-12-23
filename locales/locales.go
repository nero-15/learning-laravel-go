package locales

import (
	"go.laravel.com/lang"
	"go.laravel.com/web"
)

const SessionKey = "locale"

var Supported = []string{"ja", "en"}

// Choose serves the language the visitor picked, or else the one their
// browser prefers.
func Choose(r *web.Request, next web.Next) *web.Response {
	locale := r.Session().ValueOr(SessionKey, r.PreferredLocale())

	return next(r.WithContext(lang.WithLocale(r, locale)))
}
