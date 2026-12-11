package utils

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
)

var StripeClientProfiler = prometheus.NewCounter(prometheus.CounterOpts{
	Name: "stripe_client_error",
	Help: "Statistic used to track client errors",
})

var StripePaymentProfiler = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "stripe_payment_error",
		Help: "Tracks payment errors",
	},
	[]string{"type"},
)

var RedisPaymentProfiler = prometheus.NewCounter(prometheus.CounterOpts{
	Name: "redis_payment_error",
	Help: "Tracks Redis payment errors",
})

func NewProfiler(ctx context.Context) *prometheus.Registry {
	registry := prometheus.NewRegistry()
	registry.Register(StripeClientProfiler)
	registry.Register(StripePaymentProfiler)
	registry.Register(RedisPaymentProfiler)
	return registry
}
