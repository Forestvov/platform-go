package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const loginRateLimitKeyPrefix = "auth:rate-limit:login:"

var incrementWithTTL = redis.NewScript(`
    local count = redis.call("INCR", KEYS[1])
	if count == 1 then
		redis.call("PEXPIRE", KEYS[1], ARGV[1])
	end
	return count
`)

type RedisLoginLimiter struct {
	client      *redis.Client
	maxRequests int
	window      time.Duration
}

func NewRedisLoginLimiter(
	client *redis.Client,
	maxRequests int,
	window time.Duration,
) (*RedisLoginLimiter, error) {
	const op = "ratelimit.NewRedisLoginLimiter"

	if client == nil {
		return nil, fmt.Errorf("%s: Redis client is nil", op)
	}
	if maxRequests < 1 {
		return nil, fmt.Errorf("%s: max requests must be positive", op)
	}
	if window < time.Millisecond {
		return nil, fmt.Errorf("%s: window must be at least 1ms", op)
	}

	return &RedisLoginLimiter{
		client:      client,
		maxRequests: maxRequests,
		window:      window,
	}, nil
}

func (l *RedisLoginLimiter) Allow(ctx context.Context, subject string) (bool, error) {
	const op = "ratelimit.RedisLoginLimiter.Allow"

	if subject == "" {
		return false, fmt.Errorf("%s: subject is empty", op)
	}

	key := loginRateLimitKeyPrefix + subject
	count, err := incrementWithTTL.Run(
		ctx,
		l.client,
		[]string{key},
		l.window.Milliseconds(),
	).Int64()
	if err != nil {
		return false, fmt.Errorf("%s: increment Redis counter: %w", op, err)
	}

	return count <= int64(l.maxRequests), nil
}
