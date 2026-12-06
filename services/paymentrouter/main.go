package main

import (
	"context"
	"os"

	"paymentrouter/internal/app"
	"paymentrouter/internal/grpcclient"
	"paymentrouter/internal/utils"

	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

func preStart() (*utils.ServiceSettings, error) {
	rootDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	// Prometheus
	metrics := prometheus.NewRegistry()
	metrics.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	settings, err := utils.LoadSettings(rootDir, metrics)
	return settings, err
}

func main() {
	godotenv.Load()

	ctx := context.Background()

	if settings, err := preStart(); err != nil {
		panic(err)
	} else {
		ctx = context.WithValue(ctx, "rootDir", settings.GetRootDir())

		// Load and save all the RPC connections
		rpcConnections := grpcclient.NewGrpcConnections(ctx)
		stripe := grpcclient.LoadConnection(utils.GetProvider(utils.PROVIDER_STRIPE, settings), settings)
		rpcConnections.Conns = append(rpcConnections.Conns, stripe)

		// Start the HTTP server
		httpApp := app.NewHttpApp(ctx, settings, rpcConnections)
		err := httpApp.Start(ctx)
		if err != nil {
			panic(err)
		}
	}
}
