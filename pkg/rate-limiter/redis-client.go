package limiter

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

// Config holds Redis connection parameters.
// We use a struct to make the configuration explicit.
type Config struct {
	Addr     string
	Password string // Optional password
	DB       int    // Optional DB number
}

// NewClient creates and validates a Redis client connection.
// It takes configuration and returns a connected redis.Client or an error.
func NewClient(cfg Config) (*redis.Client, error) {
	// Use default values if not provided in config
	if cfg.Addr == "" {
		cfg.Addr = "localhost:6379"
	}
	if cfg.DB == 0 { // Redis default DB is 0
		cfg.DB = 0
	}

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Ping the Redis server to verify the connection.
	// We use a context with a timeout to avoid hanging indefinitely.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := client.Ping(ctx).Result(); err != nil {
		// If ping fails, return an error. Log it here as well for immediate feedback.
		log.Printf("Failed to ping Redis at %s: %v", cfg.Addr, err)
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	log.Printf("Successfully connected to Redis at %s", cfg.Addr)
	return client, nil
}

// GetConfigFromEnv creates a Config struct by reading environment variables.
// This makes it easy to configure Redis from the outside (e.g., via Docker env vars).
func GetConfigFromEnv() Config {
	return Config{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
		// REDIS_DB can be set to the DB number. Defaults to 0 if not set or empty.
		DB: getIntEnv("REDIS_DB", 0),
	}
}

// Helper function to parse environment variable for integer values.
func getIntEnv(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("Warning: Could not parse environment variable %s: %v. Using default value %d.", key, err, defaultValue)
		return defaultValue
	}
	return value
}
