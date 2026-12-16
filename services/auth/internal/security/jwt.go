package security

import (
	"crypto/rsa"
	"fmt"
	"os"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type accessClaims struct {
	Roles []string `json:"roles"`
	jwt.RegisteredClaims
}

type AccessTokenSigner struct {
	privateKey *rsa.PrivateKey
	keyID      string
	issuer     string
	audience   string
	accessTTL  time.Duration
}

func NewAccessTokenSigner(
	privateKeyPath string,
	keyID string,
	issuer string,
	audience string,
	accessTTL time.Duration,
) (*AccessTokenSigner, error) {
	const op = "security.NewAccessTokenSigner"

	if privateKeyPath == "" || keyID == "" || issuer == "" || audience == "" {
		return nil, fmt.Errorf("%s: JWT settings must not be empty", op)
	}
	if accessTTL <= 0 {
		return nil, fmt.Errorf("%s: access token TTL must be positive", op)
	}

	pemBytes, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("%s: read private key: %w", op, err)
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(pemBytes)
	if err != nil {
		return nil, fmt.Errorf("%s: parse RSA private key: %w", op, err)
	}
	if privateKey.N.BitLen() < 2048 {
		return nil, fmt.Errorf("%s: RSA key must be at least 2048 bits", op)
	}
	if err := privateKey.Validate(); err != nil {
		return nil, fmt.Errorf("%s: validate RSA private key: %w", op, err)
	}

	return &AccessTokenSigner{
		privateKey: privateKey,
		keyID:      keyID,
		issuer:     issuer,
		audience:   audience,
		accessTTL:  accessTTL,
	}, nil
}

func (s *AccessTokenSigner) SignAccessToken(
	user domain.AuthenticatedUser,
) (string, error) {
	const op = "security.AccessTokenSigner.SignAccessToken"

	jti, err := uuid.NewRandom()
	if err != nil {
		return "", fmt.Errorf("%s: generate token ID: %w", op, err)
	}

	now := time.Now().UTC()
	claims := accessClaims{
		Roles: user.Roles,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   user.ID.String(),
			Audience:  jwt.ClaimStrings{s.audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        jti.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.keyID

	signedToken, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", fmt.Errorf("%s: sign token: %w", op, err)
	}

	return signedToken, nil
}
