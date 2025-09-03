package limiter

import (
	"time"

	"github.com/go-redis/redis/v8"
)

// rateLimitScript is an embedded Lua script for atomic rate limiting in Redis.
// KEYS[1] = client identifier key
// ARGV[1] = limit
// ARGV[2] = window in seconds
const rateLimitScript = `
    local current_count = tonumber(redis.call('GET', KEYS[1]))

    if current_count and current_count >= tonumber(ARGV[1]) then
        return 0
    end

    local new_count = redis.call('INCR', KEYS[1])

    if tonumber(new_count) == 1 then
        redis.call('EXPIRE', KEYS[1], tonumber(ARGV[2]))
    end

    return 1
`

// RedisRateLimiter is a distributed rate limiter using Redis.
type RedisRateLimiter struct {
	client *redis.Client
	limit  int64
	window time.Duration
}

// NewRedisRateLimiter creates a new instance of the Redis rate limiter.
func NewRedisRateLimiter(client *redis.Client, limit int64, window time.Duration) *RedisRateLimiter {
	return &RedisRateLimiter{
		client: client,
		limit:  limit,
		window: window,
	}
}
