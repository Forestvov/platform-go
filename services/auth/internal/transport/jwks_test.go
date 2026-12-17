package transport

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Forestvov/platform-go/services/auth/internal/security"
)

func TestHandler_JWKS(t *testing.T) {
	want := security.JSONWebKeySet{
		Keys: []security.JSONWebKey{
			{
				KeyType:   "RSA",
				Use:       "sig",
				Algorithm: "RS256",
				KeyID:     "auth-test-key",
				Modulus:   "AQIDBA",
				Exponent:  "AQAB",
			},
		},
	}

	handler := NewHandler(nil, jwksProviderStub{jwks: want})
	req := httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil)
	recorder := httptest.NewRecorder()

	handler.JWKS(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got, want := recorder.Header().Get("Content-Type"), "application/jwk-set+json"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	if got, want := recorder.Header().Get("Cache-Control"), "public, max-age=300"; got != want {
		t.Errorf("Cache-Control = %q, want %q", got, want)
	}

	wantBody, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal expected JWKS: %v", err)
	}
	if !bytes.Equal(recorder.Body.Bytes(), wantBody) {
		t.Errorf("body = %s, want %s", recorder.Body.Bytes(), wantBody)
	}
}
