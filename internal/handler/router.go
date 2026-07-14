package handler

import (
	"github.com/go-chi/chi/v5"
)

func GetRoutes(Linkhandler *LinkHandler, HealthCheckhandler *HealthcheckHandler) *chi.Mux {
	router := chi.NewRouter()
	router.Get("/healthcheck", HealthCheckhandler.Handle)
	router.Get("/link/{shortCode}", Linkhandler.RedirectByShortCode)
	router.Post("/link", Linkhandler.PostLink)

	return router
}
