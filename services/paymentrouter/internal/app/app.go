package app

import (
	"context"

	"github.com/go-chi/chi/v5"
)

type HttpApp struct {
	router *chi.Mux
}

func NewHttpApp(ctx context.Context) *HttpApp {
	app := &HttpApp{}
	app.loadRoutes()
	return app
}
