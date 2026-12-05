package app

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type HttpApp struct {
	router *chi.Mux
}

func (h *HttpApp) Start(ctx context.Context) error {
	slog.Info("Starting HTTP server...")

	server := &http.Server{
		Addr:    ":8000",
		Handler: chi.NewRouter(),
	}

	chError := make(chan error, 1)

	go func() {
		chError <- server.ListenAndServe()
	}()

	select {
	case err := <-chError:
		server.Close()
		return err
	case <-ctx.Done():
		server.Close()
		return ctx.Err()
	}
}

func NewHttpApp(ctx context.Context) *HttpApp {
	app := &HttpApp{}
	app.loadRoutes()
	return app
}
