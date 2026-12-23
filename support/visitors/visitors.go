package visitors

import (
	"uuid"

	"go.laravel.com/web"
)

// ID names an anonymous visitor for as long as their session lasts.
func ID(r *web.Request) string {
	if id, ok := r.Session().Value[string]("visitor"); ok {
		return id
	}

	id := uuid.New().String()
	r.Session().Put("visitor", id)

	return id
}
