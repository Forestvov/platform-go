package transport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type loginRateLimiterStub struct {
	allowed bool
	err     error
	subject string
	called  bool
}

func (s *loginRateLimiterStub) Allow(
	_ context.Context,
	subject string,
) (bool, error) {
	s.called = true
	s.subject = subject
	return s.allowed, s.err
}

func TestLoginRateLimit_Allowed(t *testing.T) {
	limiter := &loginRateLimiterStub{allowed: true}
	nextCalled := false
	next := http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		nextCalled = true
		rw.WriteHeader(http.StatusNoContent)
	})

	handler := LoginRateLimit(limiter, time.Minute)(next)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = "192.0.2.10:54321"
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if !limiter.called || limiter.subject != "192.0.2.10" {
		t.Errorf("limiter called=%v, subject=%q", limiter.called, limiter.subject)
	}
	if !nextCalled {
		t.Fatal("next handler was not called")
	}
}

func TestLoginRateLimit_RejectsAndHandlesRedisError(t *testing.T) {
	tests := []struct {
		name       string
		allowed    bool
		err        error
		wantStatus int
	}{
		{name: "limit exceeded", allowed: false, wantStatus: http.StatusTooManyRequests},
		{name: "Redis unavailable", err: errors.New("Redis unavailable"), wantStatus: http.StatusServiceUnavailable},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			limiter := &loginRateLimiterStub{
				allowed: test.allowed,
				err:     test.err,
			}
			nextCalled := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				nextCalled = true
			})

			handler := LoginRateLimit(limiter, time.Minute)(next)
			req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
			req.RemoteAddr = "192.0.2.10:54321"
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, req)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
			if nextCalled {
				t.Fatal("next handler was called for a rejected request")
			}
		})
	}
}
