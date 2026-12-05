package internal

import (
	"context"
	pb "customerpurchase/gen/customerpurchase/v1"
	"log/slog"
	"uuid"
)

type PurchaseServices struct {
	pb.PurchaseServiceServer
}

func (p *PurchaseServices) CreatePurchase(ctx context.Context, req *pb.CreatePurchaseRequest) (*pb.CreatePurchaseResponse, error) {
	if req.Target == pb.PaymentTarget_PAYMENT_TARGET_STRIPE {
		slog.Info("Payment done with Stripe")
	}
	return &pb.CreatePurchaseResponse{Id: uuid.NewV7().String()}, nil
}
