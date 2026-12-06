package app

import (
	"log/slog"
	"net/http"
	"paymentrouter/internal/utils"
)

var AllowedOrigins = map[string]bool{
	"http://localhost:3000": true,
}

func Cors(metrics *utils.CustomMetrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			origin := r.Header.Get("Origin")

			if _, ok := AllowedOrigins[origin]; !ok {
				metrics.CorsRejections.Inc()
				slog.Error("Origin not allowed", "origin", origin)
				http.Error(w, "Origin not allowed", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(fn)
	}
}
