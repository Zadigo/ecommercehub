package main

import (
	"context"

	"paymentrouter/internal/grpcclient"
	"paymentrouter/internal/utils"
)

func preStart() (*utils.ServiceSettings, error) {
	settings, err := utils.LoadSettings()
	return settings, err
}

func main() {
	ctx := context.Background()

	settings, err := preStart()
	rpcConnections := grpcclient.NewGrpcConnections(ctx)
	rpcConnections.Stripe = grpcclient.LoadConnection("stripe", "http://localhost:9001", settings)

	if err != nil {
		panic(err)
	}
}
