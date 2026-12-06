package app

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func (a *HttpApp) loadRoutes() {
	a.router = chi.NewRouter()

	a.router.Use(middleware.RequestID)
	a.router.Use(middleware.ClientIPFromRemoteAddr)
	a.router.Use(middleware.Logger)
	a.router.Use(middleware.Recoverer)
	a.router.Use(Cors(a.options.GetCustomMetrics()))
	a.router.Use(middleware.AllowContentType("application/json"))
	a.router.Use(middleware.Throttle(1000))
	a.router.Use(middleware.Timeout(60 * time.Second))

	baseHandler := &BaseHandler{app: a}

	a.router.Route("/v1/", func(r chi.Router) {
		r.Post("/pay", baseHandler.DoPayment)
		r.Get("/providers", baseHandler.GetProviders)

		r.Get("/metrics", func(w http.ResponseWriter, r *http.Request) {
			promhttp.HandlerFor(a.options.GetMetricsRegistry(), promhttp.HandlerOpts{}).ServeHTTP(w, r)
		})
	})
}
