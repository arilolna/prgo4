// Package api збирає HTTP-маршрути та middleware сервісу.
package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"prgo4/internal/logging"
	"prgo4/internal/store"
)

// NewRouter створює маршрутизатор із конвеєром middleware.
func NewRouter(s store.Store) http.Handler {
	h := &handler{store: s}
	r := chi.NewRouter()

	r.Use(chimw.RequestID) // унікальний ID запиту
	r.Use(chimw.RealIP)    // реальна IP-адреса клієнта
	r.Use(logging.Requests)
	r.Use(chimw.Recoverer) // перехоплення паніки -> 500

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1/devices", func(r chi.Router) {
		r.Get("/", h.list)
		r.Post("/", h.create)

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.get)
			r.Put("/", h.replace)
			r.Delete("/", h.remove)
		})
	})
	return r
}
