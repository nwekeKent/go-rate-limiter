package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/nwekeKent/go-rate-limiter/pkg/api"
	ratelimiter "github.com/nwekeKent/go-rate-limiter/pkg/limiter"
)

func publicHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Public endpoint - no limits!"))
}

func expensiveHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Expensive endpoint (10 requests/min). Limited by IP or X-Rate-Limit-Key."))
}

func criticalHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Critical endpoint (3 requests/min). Limited by X-Rate-Limit-Key or IP."))
}

func main() {
	// --- Redis Setup ---
	redisConfig := ratelimiter.GetConfigFromEnv()
	redisClient, err := ratelimiter.NewClient(redisConfig)
	if err != nil {
		log.Fatalf("Failed to initialize Redis client: %v", err)
	}

	// --- Create Limiter Instances ---
	generalLimiter := ratelimiter.NewRedisRateLimiter(redisClient, 10, time.Minute) // 10 req/min
	strictLimiter := ratelimiter.NewRedisRateLimiter(redisClient, 3, time.Minute)   // 3 req/min

	r := chi.NewRouter()

	// --- Public Route (No Rate Limit) ---
	r.Get("/public", publicHandler)

	// --- Rate-Limited Routes ---
	r.With(generalLimiter.Middleware).Get("/expensive", expensiveHandler)
	r.With(strictLimiter.Middleware).Get("/critical", criticalHandler)

	// --- Manual Test with ?key= query param ---
	r.Get("/test-custom-key", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		key := r.URL.Query().Get("key")

		if key == "" {
			http.Error(w, "Please provide a 'key' query parameter (e.g., ?key=my-api-user)", http.StatusBadRequest)
			return
		}

		allowed, err := strictLimiter.CheckRate(ctx, key)
		if err != nil {
			log.Printf("Error checking custom key limit: %v", err)
			http.Error(w, "Error checking rate limit", http.StatusInternalServerError)
			return
		}

		if !allowed {
			http.Error(w, fmt.Sprintf("Rate limit exceeded for key: %s", key), http.StatusTooManyRequests)
			return
		}

		fmt.Fprintf(w, "Key '%s' is within limits.\n", key)
	})

	// --- ✅ External CheckRate API ---
	r.Get("/check-rate", api.MakeCheckRateHandler(strictLimiter))

	// --- Health Check ---
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// --- Start Server ---
	port := ":8085"
	log.Printf("✅ Server listening on %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
