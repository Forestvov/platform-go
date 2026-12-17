package security

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestSignedTokenVerifiesWithPublicJWKS(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}

	signer := &AccessTokenSigner{
		privateKey: privateKey,
		keyID:      "test-key-id",
		issuer:     "auth-test",
		audience:   "gateway-test",
		accessTTL:  time.Minute,
	}

	rawToken, err := signer.SignAccessToken(domain.AuthenticatedUser{
		ID:    uuid.New(),
		Roles: []string{"USER"},
	})
	if err != nil {
		t.Fatalf("sign access token: %v", err)
	}

	jwks := signer.PublicJWKS()
	if len(jwks.Keys) != 1 {
		t.Fatalf("JWKS keys count = %d, want 1", len(jwks.Keys))
	}
	jwk := jwks.Keys[0]

	modulusBytes, err := base64.RawURLEncoding.DecodeString(jwk.Modulus)
	if err != nil {
		t.Fatalf("decode JWK modulus: %v", err)
	}
	exponentBytes, err := base64.RawURLEncoding.DecodeString(jwk.Exponent)
	if err != nil {
		t.Fatalf("decode JWK exponent: %v", err)
	}

	exponent := new(big.Int).SetBytes(exponentBytes)
	if !exponent.IsInt64() {
		t.Fatal("JWK exponent does not fit in int64")
	}

	publicKey := &rsa.PublicKey{
		N: new(big.Int).SetBytes(modulusBytes),
		E: int(exponent.Int64()),
	}

	parsedToken, err := jwt.Parse(
		rawToken,
		func(token *jwt.Token) (any, error) {
			if token.Header["kid"] != jwk.KeyID {
				return nil, fmt.Errorf("unexpected kid: %v", token.Header["kid"])
			}
			return publicKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(signer.issuer),
		jwt.WithAudience(signer.audience),
	)
	if err != nil {
		t.Fatalf("verify access token with JWKS key: %v", err)
	}
	if !parsedToken.Valid {
		t.Fatal("parsed token is invalid")
	}
}
