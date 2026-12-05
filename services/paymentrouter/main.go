package main

import (
	"context"

	"paymentrouter/internal/app"
	"paymentrouter/internal/grpcclient"
	"paymentrouter/internal/utils"
)

func preStart() (*utils.ServiceSettings, error) {
	settings, err := utils.LoadSettings()
	return settings, err
}

func main() {
	ctx := context.Background()

	if settings, err := preStart(); err != nil {
		panic(err)
	} else {
		rpcConnections := grpcclient.NewGrpcConnections(ctx)
		rpcConnections.Stripe = grpcclient.LoadConnection(utils.GetProvider(utils.PROVIDER_STRIPE, settings), settings)
	}

	httpApp := app.NewHttpApp(ctx)
	err := httpApp.Start(ctx)
	if err != nil {
		panic(err)
	}
}
