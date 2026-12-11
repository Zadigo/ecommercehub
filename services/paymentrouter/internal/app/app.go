package app

import (
	"context"
	pb "ecommercehub/gen/customerpurchase/v1"
	"log/slog"
	"net/http"
	"paymentrouter/internal/grpcclient"
	"paymentrouter/internal/utils"

	"github.com/go-chi/chi/v5"
)

type HttpApp struct {
	router      *chi.Mux
	options     *utils.ServiceSettings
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
		msg := new(pb.CreateIntentResponse)

		request := &pb.CreateIntentRequest{Target: pb.PaymentTarget_PAYMENT_TARGET_STRIPE, SessionId: "", Total: 0, Items: []*pb.Items{}}
		err := conn.Invoke(ctx, pb.PurchaseService_CreateIntent_FullMethodName, request, msg)

		if err != nil {
			h.options.GetCustomMetrics().FailedRpcConnection.WithLabelValues("stripe", pb.PurchaseService_CreateIntent_FullMethodName).Inc()
			slog.Error("Error sending message", "error", err)
		} else {
			slog.Info("Got message", "message", msg.Id)
		}
	}
}

func (h *HttpApp) GetOptions() *utils.ServiceSettings {
	return h.options
}

func NewHttpApp(ctx context.Context, options *utils.ServiceSettings, connections *grpcclient.GrpcConnections) *HttpApp {
	app := &HttpApp{connections: connections, options: options}
	app.loadRoutes()
	return app
}
