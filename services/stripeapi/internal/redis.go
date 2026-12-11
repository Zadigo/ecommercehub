package internal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stripe/stripe-go/v85"
)

// PaymentRedis is a struct that provides
// methods to interact with Redis for payment-related operations.
// It allows the application to keep track of payment intents, session IDs,
// and other relevant data in a fast and efficient manner.
type PaymentRedis struct {
	redisClient *redis.Client
	storageKey  string
}

func (p *PaymentRedis) formatKey(intentID string) string {
	return fmt.Sprintf("%s:%s", p.storageKey, intentID)
}

// SetPaymentIntent stores a payment intent in Redis.
// It serializes the payment intent to JSON and saves it under a unique key.
// The payment intent is stored with an expiration time of 72 hours to ensure
// that old or unused intents are automatically cleaned up.
func (p *PaymentRedis) SetPaymentIntent(ctx context.Context, intent *stripe.PaymentIntent) error {
	b, err := json.Marshal(intent)
	if err != nil {
		return err
	}
	err = p.redisClient.HSet(ctx, p.formatKey(intent.ID), "captured", false, "response", b, "date", time.Now().Format(time.RFC3339)).Err()
	err2 := p.redisClient.Expire(ctx, p.formatKey(intent.ID), 72*time.Hour).Err() // Set expiration for the entire hash
	return errors.Join(err, err2)
}

// GetPaymentIntent retrieves a payment intent from Redis using its ID.
// It returns the payment intent if found, or an error if not found or if there was an issue with Redis.
func (p *PaymentRedis) GetPaymentIntent(ctx context.Context, intentID string) (*stripe.PaymentIntent, error) {
	data, err := p.redisClient.HGet(ctx, p.formatKey(intentID), "response").Result()
	if err != nil {
		return nil, err
	}

	var intent stripe.PaymentIntent
	if err := json.Unmarshal([]byte(data), &intent); err != nil {
		return nil, err
	}
	return &intent, nil
}

// DeletePaymentIntent removes the payment intent from Redis.
// This is useful for cleaning up old or completed payment intents to free up space in Redis.
func (p *PaymentRedis) DeletePaymentIntent(ctx context.Context, intentID string) error {
	return p.redisClient.Del(ctx, p.formatKey(intentID)).Err()
}

// UpdatePaymentIntent updates the stored payment intent in Redis.
// It overwrites the existing payment intent data with the new data provided.
// This method is useful when you need to update the payment intent's status or other details.
func (p *PaymentRedis) UpdatePaymentIntent(ctx context.Context, intent *stripe.PaymentIntent) error {
	b, err := json.Marshal(intent)
	if err != nil {
		return err
	}
	return p.redisClient.HSet(ctx, p.formatKey(intent.ID), "response", b).Err()
}

// MarkPaymentIntentAsCaptured marks a payment intent as captured in Redis.
// This is useful for tracking the status of payment intents and ensuring that
// captured intents are not processed again.
func (p *PaymentRedis) MarkPaymentIntentAsCaptured(ctx context.Context, intentID string) error {
	return p.redisClient.HSet(ctx, p.formatKey(intentID), "captured", true).Err()
}

// GetAllKeys retrieves all keys for payment intents stored in Redis.
// It returns a slice of strings containing the keys, or an error if there was an issue with Redis.
func (p *PaymentRedis) GetAllKeys(ctx context.Context) ([]string, error) {
	return p.redisClient.Keys(ctx, fmt.Sprintf("%s:*", p.storageKey)).Result()
}

func (p *PaymentRedis) IsCaptured(ctx context.Context, intentID string) (bool, error) {
	result, err := p.redisClient.HGet(ctx, p.formatKey(intentID), "captured").Result()
	if err != nil {
		return false, err
	}
	return result == "true", nil
}

func NewPaymentRedis(redisClient *redis.Client) *PaymentRedis {
	return &PaymentRedis{
		redisClient: redisClient,
		storageKey:  "payment_intents", // This is the key under which payment intents will be stored in Redis.
	}
}
