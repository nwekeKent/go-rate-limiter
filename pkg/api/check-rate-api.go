package api

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/nwekeKent/go-rate-limiter/pkg/limiter"
)

func MakeCheckRateHandler(rl *limiter.RedisRateLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		key := r.Header.Get(limiter.CustomKeyHeader)
		if strings.TrimSpace(key) == "" {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				jsonResponse(w, http.StatusInternalServerError, false, "Could not extract client IP", "")
				return
			}
			key = ip
		}

		allowed, err := rl.CheckRate(ctx, key)
		if err != nil {
			jsonResponse(w, http.StatusInternalServerError, false, "Error checking rate limit", "")
			return
		}

		if !allowed {
			jsonResponse(w, http.StatusTooManyRequests, false, "Too many requests", "")
			return
		}

		jsonResponse(w, http.StatusOK, true, fmt.Sprintf("Key '%s' is within limits.", key), "")
	}
}

// jsonResponse is a small utility to return consistent JSON responses
func jsonResponse(w http.ResponseWriter, status int, success bool, message string, err string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := map[string]interface{}{
		"success": success,
		"status":  status,
	}
	if message != "" {
		response["message"] = message
	}
	if err != "" {
		response["error"] = err
	}

	_ = json.NewEncoder(w).Encode(response)
}
