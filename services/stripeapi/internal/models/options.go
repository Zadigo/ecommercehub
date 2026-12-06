package models

import "github.com/prometheus/client_golang/prometheus"

type ProviderOptions struct {
	Host       string
	Port       string
	Prometheus *prometheus.Registry
}
