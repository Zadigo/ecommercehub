package main

import (
	"context"
	"os"

	"paymentrouter/internal/app"
	"paymentrouter/internal/grpcclient"
	"paymentrouter/internal/utils"

	"github.com/joho/godotenv"
)

func preStart() (*utils.ServiceSettings, error) {
	rootDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	settings, err := utils.LoadSettings(rootDir)
	return settings, err
}

func main() {
	godotenv.Load()

	ctx := context.Background()

	if settings, err := preStart(); err != nil {
		panic(err)
	} else {
		ctx = context.WithValue(ctx, "rootDir", settings.GetRootDir())
		rpcConnections := grpcclient.NewGrpcConnections(ctx)

		stripe := grpcclient.LoadConnection(utils.GetProvider(utils.PROVIDER_STRIPE, settings), settings)
		rpcConnections.Conns = append(rpcConnections.Conns, stripe)

		httpApp := app.NewHttpApp(ctx, rpcConnections)
		err := httpApp.Start(ctx)
		if err != nil {
			panic(err)
		}
	}
}
