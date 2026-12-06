package app

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (a *HttpApp) loadRoutes() {
	a.router = chi.NewRouter()

	a.router.Use(middleware.RequestID)
	a.router.Use(middleware.ClientIPFromRemoteAddr)
	a.router.Use(middleware.Logger)
	a.router.Use(middleware.Recoverer)
	a.router.Use(Cors)
	a.router.Use(middleware.AllowContentType("application/json"))
	a.router.Use(middleware.Throttle(1000))
	a.router.Use(middleware.Timeout(60 * time.Second))

	a.router.Route("/v1/", func(r chi.Router) {
		r.Post("/pay", func(w http.ResponseWriter, r *http.Request) {
			a.SendMessage(r.Context())
			w.WriteHeader(http.StatusOK)
		})
		r.Get("/providers", func(w http.ResponseWriter, r *http.Request) {
			providers := []string{}
			for _, c := range a.connections.Conns {
				providers = append(providers, c.Target())
			}
			w.Write([]byte(strings.Join(providers, ",")))
		})
	})
}
