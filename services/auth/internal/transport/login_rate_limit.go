package transport

import (
	"context"
	"fmt"
	"math"
	"net"
	"net/http"
	"strconv"
	"time"
)

type LoginRateLimiter interface {
	Allow(ctx context.Context, subject string) (bool, error)
}

func LoginRateLimit(
	limiter LoginRateLimiter,
	window time.Duration,
) func(http.Handler) http.Handler {
	const op = "transport.LoginRateLimit"
	_ = op // TODO: использовать при подключении логгера

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ip, err := clientIP(r.RemoteAddr)
			if err != nil {
				http.Error(rw, "internal server error", http.StatusInternalServerError)
				return
			}

			allowed, err := limiter.Allow(r.Context(), ip)
			if err != nil {
				http.Error(rw, "login temporarily unavailable", http.StatusServiceUnavailable)
				return
			}
			if !allowed {
				retryAfter := int(math.Ceil(window.Seconds()))
				if retryAfter < 1 {
					retryAfter = 1
				}
				rw.Header().Set("Retry-After", strconv.Itoa(retryAfter))
				http.Error(rw, "too many login attempts", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(rw, r)
		})
	}
}

func clientIP(remoteAddr string) (string, error) {
	const op = "transport.clientIP"

	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return "", fmt.Errorf("%s: split remote address: %w", op, err)
	}

	ip := net.ParseIP(host)
	if ip == nil {
		return "", fmt.Errorf("%s: invalid IP address", op)
	}

	return ip.String(), nil
}
