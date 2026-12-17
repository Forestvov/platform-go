package security

import (
	"encoding/base64"
	"encoding/hex"
	"testing"
)

func TestGenerateRefreshToken(t *testing.T) {
	rawToken, tokenHash, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	decodedToken, err := base64.RawURLEncoding.DecodeString(rawToken)
	if err != nil {
		t.Fatalf("decode refresh token: %v", err)
	}
	if len(decodedToken) != refreshTokenEntropyBytes {
		t.Fatalf(
			"token entropy bytes = %d, want %d",
			len(decodedToken),
			refreshTokenEntropyBytes,
		)
	}

	if got := HashRefreshToken(rawToken); got != tokenHash {
		t.Fatalf("token hash = %q, want %q", tokenHash, got)
	}

	if _, err := hex.DecodeString(tokenHash); err != nil {
		t.Fatalf("token hash is not valid hex: %v", err)
	}

	anotherToken, _, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken() second call error = %v", err)
	}
	if rawToken == anotherToken {
		t.Fatal("GenerateRefreshToken() returned the same token twice")
	}
}
