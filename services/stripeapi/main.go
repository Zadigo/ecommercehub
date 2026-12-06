package main

import (
	"cmp"
	"context"
	"os"

	"stripeapi/internal"
	"stripeapi/internal/models"

	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

func preStartup(options *models.ProviderOptions) {
	godotenv.Load(".env")

	promRegistry := prometheus.NewRegistry()
	promRegistry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	options.Prometheus = promRegistry
}

func main() {
	ctx := context.Background()

	host := cmp.Or(os.Getenv("HOST"), "localhost")
	port := cmp.Or(os.Getenv("PORT"), "9001")
	options := &models.ProviderOptions{
		Host: host,
		Port: port,
	}

	preStartup(options)
	app := internal.NewApp(ctx, nil, options)
	app.Start(ctx)
}
