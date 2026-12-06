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
	Conns []*grpc.ClientConn
}

func NewGrpcConnections(ctx context.Context) *GrpcConnections {
	connections := &GrpcConnections{}
	return connections
}

func LoadConnection(provider *utils.Provider, settings *utils.ServiceSettings) *grpc.ClientConn {
	var priv ed25519.PrivateKey
	var conn *grpc.ClientConn
	var err error

	if !settings.Debug {
		// priv, err := grpcclient.LoadPrivateKey(os.Getenv("GRPC_SIGNING_KEY_PATH"))
		// if err != nil && utils.IsProduction() {
		// 	return nil, err
		// } else {
		// 	slog.Error("Failed to load signing key", "err", err)
		// }

		conn, err = NewSecuredGrpcClient(provider.Address, &tls.Config{}, priv, "key-1")
	} else {
		slog.Warn("Using RPC server in insecure mode", "addr", provider.Address)
		conn, err = NewInsecureGrpcClient(provider.Address)
	}

	if err != nil {
		slog.Error("Failed to load connection", "err", err)
	} else {
		slog.Info("Connection loaded", "name", provider.Name)
	}

	return conn
}
