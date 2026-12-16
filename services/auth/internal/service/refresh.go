package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/Forestvov/platform-go/services/auth/internal/security"
)

func (s *Auth) Refresh(
	ctx context.Context,
	rawRefreshToken string,
) (domain.TokenPair, error) {
	const op = "service.Auth.Refresh"

	if rawRefreshToken == "" {
		return domain.TokenPair{}, fmt.Errorf(
			"%s: %w", op, domain.ErrInvalidRefreshToken,
		)
	}

	newRefreshToken, newTokenHash, err := security.GenerateRefreshToken()
	if err != nil {
		return domain.TokenPair{}, fmt.Errorf("%s: generate refresh token: %w", op, err)
	}

	user, err := s.authRepository.RotateRefreshSession(
		ctx,
		security.HashRefreshToken(rawRefreshToken),
		newTokenHash,
		time.Now().UTC().Add(s.refreshTTL),
	)
	if err != nil {
		return domain.TokenPair{}, fmt.Errorf("%s: rotate refresh session: %w", op, err)
	}

	accessToken, err := s.tokenSigner.SignAccessToken(user)
	if err != nil {
		return domain.TokenPair{}, fmt.Errorf("%s: sign access token: %w", op, err)
	}

	return domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}
