package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

const refreshTokenEntropyBytes = 32

func GenerateRefreshToken() (string, string, error) {
	const op = "security.GenerateRefreshToken"

	randomBytes := make([]byte, refreshTokenEntropyBytes)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", fmt.Errorf("%s: generate token bytes: %w", op, err)
	}

	rawToken := base64.RawURLEncoding.EncodeToString(randomBytes)
	tokenHash := HashRefreshToken(rawToken)

	return rawToken, tokenHash, nil
}

func HashRefreshToken(rawToken string) string {
	hash := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(hash[:])
}
