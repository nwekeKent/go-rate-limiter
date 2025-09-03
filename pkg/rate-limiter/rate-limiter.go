package limiter

import (
	"context"
	"fmt"
	"net" // For potential IP fallback
	"net/http"
	"strings" // For trimming whitespace
	"time"
)

// ... (rateLimitScript and RedisRateLimiter struct remain the same) ...

// Define a header name that consumers can use to pass their custom key.
const CustomKeyHeader = "X-Rate-Limit-Key"

// Middleware is an HTTP middleware that applies rate limiting.
// It prioritizes a custom key from a header, falling back to IP if necessary.
func (rl *RedisRateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context() // Use the request's context for tracing and cancellation

		// Try to get the key from our custom header
		keyIdentifier := r.Header.Get(CustomKeyHeader)

		// If the custom header is empty, fall back to using the client's IP address.
		if strings.TrimSpace(keyIdentifier) == "" {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				// If we can't even get the IP, it's an internal server error.
				http.Error(w, "Internal Server Error: Could not derive client IP", http.StatusInternalServerError)
				return
			}
			keyIdentifier = ip // Use the IP as the key
		}

		// Now use the core CheckRate function with the determined key.
		allowed, err := rl.CheckRate(ctx, keyIdentifier)
		if err != nil {
			// Fail open: Log the error and allow the request to proceed.
			fmt.Printf("Rate limiter check failed for key %q: %v. Failing open.\n", keyIdentifier, err)
			next.ServeHTTP(w, r)
			return
		}

		if !allowed {
			// Deny the request if the rate limit is exceeded.
			http.Error(w, fmt.Sprintf("Too many requests from key: %s", keyIdentifier), http.StatusTooManyRequests)
			return
		}

		// If allowed, proceed to the next handler.
		next.ServeHTTP(w, r)
	})
}

// CheckRate checks if a request with a given key identifier is allowed.
// This function is the core logic and expects a valid, non-empty keyIdentifier.
func (rl *RedisRateLimiter) CheckRate(ctx context.Context, keyIdentifier string) (bool, error) {
	if strings.TrimSpace(keyIdentifier) == "" {
		return false, fmt.Errorf("keyIdentifier cannot be empty or whitespace")
	}

	windowKeyUnix := time.Now().Truncate(rl.window).Unix()
	// Use fmt.Sprintf for correct conversion of int64 to string for the Redis key.
	redisKey := fmt.Sprintf("ratelimit:%s:%d", keyIdentifier, windowKeyUnix)

	result, err := rl.client.Eval(ctx, rateLimitScript, []string{redisKey}, rl.limit, int64(rl.window.Seconds())).Result()
	if err != nil {
		return false, fmt.Errorf("redis eval failed for key %q: %w", redisKey, err)
	}

	allowed, ok := result.(int64)
	if !ok || allowed == 0 {
		return false, nil // Denied, but no Redis error occurred
	}

	return true, nil // Allowed
}

// CheckRateHTTP is the external API handler. It expects the key in a header.
func (rl *RedisRateLimiter) CheckRateHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	keyIdentifier := r.Header.Get(CustomKeyHeader) // Expect the key in the configured header

	if strings.TrimSpace(keyIdentifier) == "" {
		http.Error(w, fmt.Sprintf("%s header is required for the API", CustomKeyHeader), http.StatusBadRequest)
		return
	}

	allowed, err := rl.CheckRate(ctx, keyIdentifier)
	if err != nil {
		// Fail open for API calls too. Log the error.
		fmt.Printf("Error in CheckRateHTTP for key %q: %v. Failing open.\n", keyIdentifier, err)
		w.WriteHeader(http.StatusOK) // Allow, but log the error
		return
	}

	if !allowed {
		http.Error(w, fmt.Sprintf("Too Many Requests for key: %s", keyIdentifier), http.StatusTooManyRequests)
		return
	}

	w.WriteHeader(http.StatusOK) // Indicate allowed
}
