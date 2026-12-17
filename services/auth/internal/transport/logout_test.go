package transport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type logoutUseCaseStub struct {
	AuthUseCase

	refreshToken string
	err          error
	called       bool
}

func (s *logoutUseCaseStub) Logout(
	_ context.Context,
	rawRefreshToken string,
) error {
	s.called = true
	s.refreshToken = rawRefreshToken
	return s.err
}

func TestHandler_Logout_Success(t *testing.T) {
	auth := &logoutUseCaseStub{}
	handler := NewHandler(auth, jwksProviderStub{})

	req := httptest.NewRequest(
		http.MethodPost,
		"/auth/logout",
		strings.NewReader(`{"refresh_token":"refresh-token-value"}`),
	)
	recorder := httptest.NewRecorder()

	handler.Logout(recorder, req)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if !auth.called {
		t.Fatal("Logout use case was not called")
	}
	if auth.refreshToken != "refresh-token-value" {
		t.Errorf("refresh token = %q", auth.refreshToken)
	}
	if recorder.Body.Len() != 0 {
		t.Errorf("response body = %q, want empty", recorder.Body.String())
	}
}

func TestHandler_Logout_InvalidBody(t *testing.T) {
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
			auth := &logoutUseCaseStub{}
			handler := NewHandler(auth, jwksProviderStub{})

			req := httptest.NewRequest(
				http.MethodPost,
				"/auth/logout",
				strings.NewReader(test.body),
			)
			recorder := httptest.NewRecorder()

			handler.Logout(recorder, req)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
			if auth.called {
				t.Fatal("Logout use case was called for an invalid body")
			}
		})
	}
}

func TestHandler_Logout_UseCaseError(t *testing.T) {
	auth := &logoutUseCaseStub{err: errors.New("database unavailable")}
	handler := NewHandler(auth, jwksProviderStub{})

	req := httptest.NewRequest(
		http.MethodPost,
		"/auth/logout",
		strings.NewReader(`{"refresh_token":"refresh-token-value"}`),
	)
	recorder := httptest.NewRecorder()

	handler.Logout(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}
