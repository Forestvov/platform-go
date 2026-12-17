package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestRedisLoginLimiter(
	t *testing.T,
	maxRequests int,
	window time.Duration,
) (*miniredis.Miniredis, *redis.Client, *RedisLoginLimiter) {
	t.Helper()

	server, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}
	t.Cleanup(server.Close)

	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close Redis client: %v", err)
		}
	})

	limiter, err := NewRedisLoginLimiter(client, maxRequests, window)
	if err != nil {
		t.Fatalf("create limiter: %v", err)
	}

	return server, client, limiter
}

func TestRedisLoginLimiter_AllowUntilLimit(t *testing.T) {
	const (
		maxRequests = 2
		window      = 5 * time.Second
		subject     = "192.0.2.1"
	)

	server, _, limiter := newTestRedisLoginLimiter(t, maxRequests, window)
	key := loginRateLimitKeyPrefix + subject

	for attempt := 1; attempt <= 3; attempt++ {
		allowed, err := limiter.Allow(context.Background(), subject)
		if err != nil {
			t.Fatalf("Allow() attempt %d error = %v", attempt, err)
		}

		wantAllowed := attempt <= maxRequests
		if allowed != wantAllowed {
			t.Errorf("Allow() attempt %d = %v, want %v", attempt, allowed, wantAllowed)
		}
	}

	if !server.Exists(key) {
		t.Fatal("rate limit key was not created")
	}
	if got := server.TTL(key); got != window {
		t.Errorf("key TTL = %v, want %v", got, window)
	}
}

func TestRedisLoginLimiter_SeparatesSubjects(t *testing.T) {
	_, _, limiter := newTestRedisLoginLimiter(t, 1, time.Minute)

	firstAllowed, err := limiter.Allow(context.Background(), "192.0.2.1")
	if err != nil {
		t.Fatalf("Allow() first subject error = %v", err)
	}
	if !firstAllowed {
		t.Fatal("first request for first subject was rejected")
	}

	secondRequestAllowed, err := limiter.Allow(context.Background(), "192.0.2.1")
	if err != nil {
		t.Fatalf("Allow() second request error = %v", err)
	}
	if secondRequestAllowed {
		t.Fatal("second request for first subject was allowed")
	}

	otherSubjectAllowed, err := limiter.Allow(context.Background(), "192.0.2.2")
	if err != nil {
		t.Fatalf("Allow() other subject error = %v", err)
	}
	if !otherSubjectAllowed {
		t.Fatal("first request for another subject was rejected")
	}
}

func TestRedisLoginLimiter_WindowExpires(t *testing.T) {
	const (
		window  = 5 * time.Second
		subject = "192.0.2.1"
	)

	server, _, limiter := newTestRedisLoginLimiter(t, 1, window)

	allowed, err := limiter.Allow(context.Background(), subject)
	if err != nil || !allowed {
		t.Fatalf("first Allow() = (%v, %v), want (true, nil)", allowed, err)
	}

	server.FastForward(window)

	allowed, err = limiter.Allow(context.Background(), subject)
	if err != nil || !allowed {
		t.Fatalf("Allow() after expiry = (%v, %v), want (true, nil)", allowed, err)
	}
}

func TestRedisLoginLimiter_WindowDoesNotResetOnEachRequest(t *testing.T) {
	const (
		window  = 5 * time.Second
		subject = "192.0.2.1"
	)

	server, _, limiter := newTestRedisLoginLimiter(t, 1, window)
	key := loginRateLimitKeyPrefix + subject

	if allowed, err := limiter.Allow(context.Background(), subject); err != nil || !allowed {
		t.Fatalf("first Allow() = (%v, %v), want (true, nil)", allowed, err)
	}

	server.FastForward(2 * time.Second)

	if allowed, err := limiter.Allow(context.Background(), subject); err != nil || allowed {
		t.Fatalf("second Allow() = (%v, %v), want (false, nil)", allowed, err)
	}

	if got, want := server.TTL(key), 3*time.Second; got != want {
		t.Errorf("key TTL = %v, want %v", got, want)
	}
}

func TestNewRedisLoginLimiter_RejectsInvalidConfig(t *testing.T) {
	_, client, _ := newTestRedisLoginLimiter(t, 1, time.Second)

	tests := []struct {
		name        string
		client      *redis.Client
		maxRequests int
		window      time.Duration
	}{
		{name: "nil client", client: nil, maxRequests: 1, window: time.Second},
		{name: "non-positive limit", client: client, maxRequests: 0, window: time.Second},
		{name: "zero window", client: client, maxRequests: 1, window: 0},
		{name: "sub-millisecond window", client: client, maxRequests: 1, window: time.Microsecond},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewRedisLoginLimiter(test.client, test.maxRequests, test.window)
			if err == nil {
				t.Fatal("NewRedisLoginLimiter() error = nil, want error")
			}
		})
	}
}

func TestRedisLoginLimiter_RedisUnavailable(t *testing.T) {
	server, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}

	addr := server.Addr()
	server.Close()

	client := redis.NewClient(&redis.Options{Addr: addr})
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close Redis client: %v", err)
		}
	})

	limiter, err := NewRedisLoginLimiter(client, 1, time.Minute)
	if err != nil {
		t.Fatalf("create limiter: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	allowed, err := limiter.Allow(ctx, "192.0.2.1")
	if err == nil {
		t.Fatal("Allow() error = nil, want Redis connection error")
	}
	if allowed {
		t.Fatal("Allow() = true when Redis is unavailable")
	}
}

func TestRedisLoginLimiter_ConcurrentRequestsRespectLimit(t *testing.T) {
	const (
		maxRequests   = 7
		totalRequests = 50
		subject       = "192.0.2.1"
	)

	_, _, limiter := newTestRedisLoginLimiter(t, maxRequests, time.Minute)

	type result struct {
		allowed bool
		err     error
	}

	results := make(chan result, totalRequests)

	for i := 0; i < totalRequests; i++ {
		go func() {
			allowed, err := limiter.Allow(context.Background(), subject)
			results <- result{allowed: allowed, err: err}
		}()
	}

	allowedCount := 0
	for i := 0; i < totalRequests; i++ {
		result := <-results
		if result.err != nil {
			t.Fatalf("Allow() error = %v", result.err)
		}
		if result.allowed {
			allowedCount++
		}
	}

	if allowedCount != maxRequests {
		t.Errorf("allowed requests = %d, want %d", allowedCount, maxRequests)
	}
}
