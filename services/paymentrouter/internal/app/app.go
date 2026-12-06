package app

import (
	"context"
	pb "ecommercehub/gen/customerpurchase/v1"
	"log/slog"
	"net/http"
	"paymentrouter/internal/grpcclient"

	"github.com/go-chi/chi/v5"
)

type HttpApp struct {
	router      *chi.Mux
	connections *grpcclient.GrpcConnections
}

func (h *HttpApp) Start(ctx context.Context) error {
	slog.Info("Starting HTTP server...")

	server := &http.Server{
		Addr:    ":8080",
		Handler: h.router,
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

func (h *HttpApp) SendMessage(ctx context.Context) {
	for _, conn := range h.connections.Conns {
		msg := new(pb.CreatePurchaseResponse)
		err := conn.Invoke(ctx, pb.PurchaseService_CreatePurchase_FullMethodName, &pb.CreatePurchaseRequest{ProductIds: []string{"1"}, Target: pb.PaymentTarget_PAYMENT_TARGET_STRIPE}, msg)

		if err != nil {
			slog.Error("Error sending message", "error", err)
		} else {
			slog.Info("Got message", "message", msg.Id)
		}
	}
}

func NewHttpApp(ctx context.Context, connections *grpcclient.GrpcConnections) *HttpApp {
	app := &HttpApp{connections: connections}
	app.loadRoutes()
	return app
}
