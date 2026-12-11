package internal

import (
	"context"
	pb "ecommercehub/gen/customerpurchase/v1"
	"fmt"
	"log/slog"
	"os"
	"stripeapi/internal/backend"
	"stripeapi/internal/models"
	"stripeapi/internal/utils"
	"uuid"

	"github.com/stripe/stripe-go/v85"
)

type PaymentApi struct {
	PaymentClient *stripe.Client
}

// SetupStripeClient initializes the Stripe client with the API key
// from the environment variable.
func (p *PaymentApi) SetupStripeClient() error {
	key := os.Getenv("STRIPE_API_KEY")

	if key == "" {
		utils.StripeClientProfiler.Inc()
		return fmt.Errorf("STRIPE_API_KEY environment variable is not set")
	}

	p.PaymentClient = stripe.NewClient(key)
	return nil
}

type PurchaseServices struct {
	pb.PurchaseServiceServer
}

func (p *PurchaseServices) CreateIntent(ctx context.Context, req *pb.CreateIntentRequest) (*pb.CreateIntentResponse, error) {
	// Try to get an active customer from the shop database. We should receeive
	// a customer ID that we can use to create the payment intent since Django
	// automatically creates a Stripe customer for each user that registers
	// on the platform. If a customer does not exist, we will be able to update
	// it later in the UpdateIntent method once the customer creates his account.
	// var customerID string

	// requestData, _ := json.Marshal(map[string]any{"email": "something@gmail.com"})
	// reader := bytes.NewReader(requestData)

	// responseData := map[string]any{"customerId": ""}
	// err := utilities.SendRequest("https://example.com/", reader, responseData)

	// if err != nil {
	// 	// Do something
	// } else {
	// 	if id, ok := responseData["customerId"].(string); ok {
	// 		customerID = id
	// 	}
	// }

	api := &PaymentApi{}

	options := &stripe.PaymentIntentCreateParams{
		// Customer:    stripe.String(customerID),
		// ReturnURL:   stripe.String("https://example.com/return_url"),
		// PaymentMethod: stripe.String("pm_card_visa"),
		// Set a default amount of 0.50 EUR for creation. This will be overridden during
		// the cusomter's checkout process when the total amount is calculated.
		Amount:           stripe.Int64(0.50 * 100), // Convert to cents
		Currency:         stripe.String(string(stripe.CurrencyEUR)),
		Description:      stripe.String("Test Payment Intent"),
		Metadata:         map[string]string{"sessionId": req.SessionId},
		SetupFutureUsage: stripe.String("off_session"),
		AmountDetails: &stripe.PaymentIntentCreateAmountDetailsParams{
			LineItems: models.CreateLineItems(req.Items),
		},
		PaymentMethodTypes: []*string{
			stripe.String("card"),
		},
	}

	if req.Total > 0 {
		options.Amount = stripe.Int64(int64(req.Total * 100))
	}

	intent, err := api.PaymentClient.V1PaymentIntents.Create(ctx, options)
	if err != nil {
		utils.StripePaymentProfiler.WithLabelValues("create").Inc()
		slog.Error("Failed to create payment intent", "error", err)
		return nil, err
	}

	client, err := backend.CreateRedisConnection(ctx)
	if err != nil {
		utils.RedisPaymentProfiler.Inc()
		slog.Error("Failed to connect to Redis", "error", err)
		return nil, err
	}

	// Store the payment intent in Redis
	redisHandler := NewPaymentRedis(client)
	err = redisHandler.SetPaymentIntent(ctx, intent)
	if err != nil {
		utils.RedisPaymentProfiler.Inc()
		slog.Error("Failed to store payment intent in Redis", "error", err)
		return nil, err
	}
	return &pb.CreateIntentResponse{
		Id:              uuid.NewV7().String(),
		PaymentIntentId: intent.ID,
		Message:         "Payment intent created successfully",
	}, nil
}

func (p *PurchaseServices) UpdateIntent(ctx context.Context, req *pb.UpdateIntentRequest) (*pb.UpdateIntentResponse, error) {
	api := &PaymentApi{}

	params := &stripe.PaymentIntentUpdateParams{
		// Update the customer ID when the user creates an account
		// and we have a valid customer ID to associate with the payment intent.
		Customer:     stripe.String(req.CustomerId),
		Amount:       stripe.Int64(int64(req.Total * 100)), // Convert to cents
		ReceiptEmail: stripe.String(req.Email),
		AmountDetails: &stripe.PaymentIntentUpdateAmountDetailsParams{
			LineItems: models.UpdateLineItems(req.Items),
		},
		Shipping: &stripe.ShippingDetailsParams{
			Name:  stripe.String(fmt.Sprintf("%s %s", req.Shipment.Firstname, req.Shipment.Lastname)),
			Phone: stripe.String(req.Shipment.Telephone),
			Address: &stripe.AddressParams{
				City:       stripe.String(req.Shipment.City),
				Country:    stripe.String(req.Shipment.Country),
				Line1:      stripe.String(req.Shipment.AddressLine),
				Line2:      stripe.String(""),
				PostalCode: stripe.String(req.Shipment.PostalCode),
				State:      stripe.String(req.Shipment.State),
			},
		},
	}

	intent, err := api.PaymentClient.V1PaymentIntents.Update(ctx, req.PaymentIntentId, params)
	if err != nil {
		return nil, err
	}

	client, err := backend.CreateRedisConnection(ctx)
	if err != nil {
		return nil, err
	}
	redisHandler := NewPaymentRedis(client)
	err = redisHandler.UpdatePaymentIntent(ctx, intent)
	if err != nil {
		utils.RedisPaymentProfiler.Inc()
		slog.Error("Failed to store payment intent in Redis", "error", err)
		return nil, err
	}

	return &pb.UpdateIntentResponse{
		PaymentIntentId: intent.ID,
		Message:         "Payment intent updated successfully",
	}, nil
}

func (p *PurchaseServices) CaptureIntent(ctx context.Context, req *pb.CaptureIntentRequest) (*pb.CaptureIntentResponse, error) {
	api := &PaymentApi{}

	// Attach the payment method to the customer
	updateCustomerData := &stripe.CustomerUpdateParams{
		Source: stripe.String(req.Token),
	}
	customer, err := api.PaymentClient.V1Customers.Update(ctx, req.CustomerId, updateCustomerData)
	if err != nil {
		utils.StripeClientProfiler.Inc()
		slog.Error("Failed to update customer", "error", err)
		return nil, err
	}

	intent, err := api.PaymentClient.V1PaymentIntents.Confirm(ctx, req.PaymentIntentId, &stripe.PaymentIntentConfirmParams{
		ReturnURL: stripe.String("https://example.com/return_url"),
		// PaymentMethod: stripe.String("pm_card_mastercard"),
		PaymentMethod: stripe.String(req.Card),
	})

	if err != nil {
		utils.StripePaymentProfiler.WithLabelValues("capture").Inc()
		slog.Error("Failed to capture intent", "error", err)
		return nil, err
	}

	client, err := backend.CreateRedisConnection(ctx)
	if err != nil {
		return nil, err
	}
	redisHandler := NewPaymentRedis(client)
	err = redisHandler.UpdatePaymentIntent(ctx, intent)
	if err != nil {
		utils.RedisPaymentProfiler.Inc()
		slog.Error("Failed to connect to Redis", "error", err)
		return nil, err
	}

	return &pb.CaptureIntentResponse{
		Id:              uuid.New().String(),
		PaymentIntentId: req.PaymentIntentId,
		CustomerId:      customer.ID,
	}, nil
}
