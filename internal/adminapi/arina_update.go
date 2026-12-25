package adminapi

import (
	"github.com/go-chi/chi/v5"

	"github.com/bropines/rdpanel/internal/arinaupdate"
)

func registerArinaUpdate(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(RequireAdmin)
		r.Get("/arina/update", arinaupdate.Status)
		r.Put("/arina/update/installer", arinaupdate.Upload)
		r.Post("/arina/update", arinaupdate.Publish)
	})
}
