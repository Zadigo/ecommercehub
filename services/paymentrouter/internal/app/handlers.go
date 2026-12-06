package app

import (
	"net/http"
	"strings"
)

type BaseHandler struct {
	app *HttpApp
}

func (b *BaseHandler) DoPayment(w http.ResponseWriter, r *http.Request) {
	b.app.options.GetCustomMetrics().NumberOfPayments.WithLabelValues("stripe").Inc()
	b.app.SendMessage(r.Context())
	w.WriteHeader(http.StatusOK)
}

func (b *BaseHandler) GetProviders(w http.ResponseWriter, r *http.Request) {
	providers := []string{}
	for _, c := range b.app.connections.Conns {
		providers = append(providers, c.Target())
	}
	w.Write([]byte(strings.Join(providers, ",")))
}
