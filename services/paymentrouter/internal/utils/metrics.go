package utils

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type CustomMetrics struct {
	CorsRejections   prometheus.Counter
	NumberOfPayments *prometheus.CounterVec
}

func NewCustomMetrics(metricsRegistry *prometheus.Registry) *CustomMetrics {
	return &CustomMetrics{
		CorsRejections: promauto.With(metricsRegistry).NewCounter(prometheus.CounterOpts{
			Name:      "cors_errors",
			Namespace: "go_router",
		}),
		NumberOfPayments: promauto.With(metricsRegistry).NewCounterVec(prometheus.CounterOpts{
			Name:      "number_of_payments",
			Namespace: "go_router",
		}, []string{}),
	}
}
