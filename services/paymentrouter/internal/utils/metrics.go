package utils

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type CustomMetrics struct {
	CorsRejections      prometheus.Counter
	NumberOfPayments    *prometheus.CounterVec
	FailedRpcConnection *prometheus.CounterVec
}

func NewCustomMetrics(metricsRegistry *prometheus.Registry) *CustomMetrics {
	factory := promauto.With(metricsRegistry)

	return &CustomMetrics{
		CorsRejections: factory.NewCounter(prometheus.CounterOpts{
			Name: "cors_errors",
			Help: "Number of failed requests due to CORS errors",
		}),
		NumberOfPayments: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "number_of_payments",
			Help: "Number of events that requested a payment to a given backend",
		}, []string{"backend"}),
		FailedRpcConnection: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "failed_rpc_connection",
			Help: "Number of failed RPC connections",
		}, []string{"backend", "method"}),
	}
}
