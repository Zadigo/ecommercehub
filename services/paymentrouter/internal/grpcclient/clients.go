package grpcclient

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"log/slog"
	"paymentrouter/internal/utils"

	"google.golang.org/grpc"
)

type GrpcConnections struct {
	Stripe *grpc.ClientConn
}

func NewGrpcConnections(ctx context.Context) *GrpcConnections {
	connections := &GrpcConnections{}
	return connections
}

func LoadConnection(name, address string, settings *utils.ServiceSettings) *grpc.ClientConn {
	var priv ed25519.PrivateKey
	var conn *grpc.ClientConn
	var err error

	if !settings.Config.Debug {
		// priv, err := grpcclient.LoadPrivateKey(os.Getenv("GRPC_SIGNING_KEY_PATH"))
		// if err != nil && utils.IsProduction() {
		// 	return nil, err
		// } else {
		// 	slog.Error("Failed to load signing key", "err", err)
		// }

		conn, err = NewSecuredGrpcClient(address, &tls.Config{}, priv, "key-1")
	} else {
		conn, err = NewInsecureGrpcClient(address)
		slog.Warn("Using RPC server in insecure mode")
	}

	if err != nil {
		slog.Error("Failed to load connection", "err", err)
	} else {
		slog.Info("Connection loaded", "name", name)
	}

	return conn
}
