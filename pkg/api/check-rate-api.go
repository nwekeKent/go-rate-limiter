package api

import (
	"net"
	"net/http"
	"strings"

	"github.com/nwekekent/go-rate-limiter/pkg/limiter"
)

func MakeCheckRateHandler(limiter *limiter.RedisRateLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		key := r.Header.Get(limiter.CustomKeyHeader)
		if strings.TrimSpace(key) == "" {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				http.Error(w, "Could not extract client IP", http.StatusInternalServerError)
				return
			}
			key = ip
		}

		allowed, err := limiter.CheckRate(ctx, key)
		if err != nil {
			http.Error(w, "Error checking rate limit", http.StatusInternalServerError)
			return
		}

		if !allowed {
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Allowed"))
	}
}
