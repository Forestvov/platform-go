package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/Forestvov/platform-go/services/auth/internal/security"
)

type authUseCaseStub struct {
	AuthUseCase

	refreshToken string
	tokens       domain.TokenPair
	err          error
	called       bool
}

func (s *authUseCaseStub) Refresh(
	_ context.Context,
	rawRefreshToken string,
) (domain.TokenPair, error) {
	s.refreshToken = rawRefreshToken
	s.called = true
	return s.tokens, s.err
}

type jwksProviderStub struct {
	jwks security.JSONWebKeySet
}

func (s jwksProviderStub) PublicJWKS() security.JSONWebKeySet {
	return s.jwks
}

func TestHandler_Refresh_Success(t *testing.T) {
	auth := &authUseCaseStub{
		tokens: domain.TokenPair{
			AccessToken:  "new-access-token",
			RefreshToken: "new-refresh-token",
		},
	}
	handler := NewHandler(auth, jwksProviderStub{})

	req := httptest.NewRequest(
		http.MethodPost,
		"/auth/refresh",
		strings.NewReader(`{"refresh_token":"old-refresh-token"}`),
	)
	recorder := httptest.NewRecorder()

	handler.Refresh(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if auth.refreshToken != "old-refresh-token" {
		t.Errorf("refresh token passed to use case = %q", auth.refreshToken)
	}

	var response loginResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.AccessToken != "new-access-token" {
		t.Errorf("access_token = %q", response.AccessToken)
	}
	if response.RefreshToken != "new-refresh-token" {
		t.Errorf("refresh_token = %q", response.RefreshToken)
	}
	if response.TokenType != "Bearer" {
		t.Errorf("token_type = %q, want %q", response.TokenType, "Bearer")
	}
}

func TestHandler_Refresh_InvalidToken(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "unknown token", err: domain.ErrInvalidRefreshToken},
		{name: "reused token", err: domain.ErrRefreshTokenReuse},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			auth := &authUseCaseStub{err: test.err}
			handler := NewHandler(auth, jwksProviderStub{})

			req := httptest.NewRequest(
				http.MethodPost,
				"/auth/refresh",
				strings.NewReader(`{"refresh_token":"some-token"}`),
			)
			recorder := httptest.NewRecorder()

			handler.Refresh(recorder, req)

			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
			}
			if got, want := recorder.Body.String(), "invalid refresh token\n"; got != want {
				t.Errorf("body = %q, want %q", got, want)
			}
		})
	}
}

func TestHandler_Refresh_InvalidBody(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "malformed JSON", body: `not-json`},
		{name: "missing token", body: `{}`},
		{name: "empty token", body: `{"refresh_token":""}`},
		{name: "unknown field", body: `{"refresh_token":"token","extra":"value"}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			auth := &authUseCaseStub{}
			handler := NewHandler(auth, jwksProviderStub{})

			req := httptest.NewRequest(
				http.MethodPost,
				"/auth/refresh",
				strings.NewReader(test.body),
			)
			recorder := httptest.NewRecorder()

			handler.Refresh(recorder, req)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
			if auth.called {
				t.Fatal("use case was called for an invalid request body")
			}
		})
	}
}
