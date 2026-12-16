package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/Forestvov/platform-go/services/auth/internal/security"
)

func (s *Auth) Login(
	ctx context.Context,
	email string,
	password string,
) (domain.TokenPair, error) {
	const op = "service.Auth.Login"

	user, err := s.Authenticate(ctx, email, password)
	if err != nil {
		return domain.TokenPair{}, fmt.Errorf("%s: authenticate: %w", op, err)
	}

	accessToken, err := s.tokenSigner.SignAccessToken(user)
	if err != nil {
		return domain.TokenPair{}, fmt.Errorf("%s: sign access token: %w", op, err)
	}

	refreshToken, refreshHash, err := security.GenerateRefreshToken()
	if err != nil {
		return domain.TokenPair{}, fmt.Errorf("%s: generate refresh token: %w", op, err)
	}

	expiresAt := time.Now().UTC().Add(s.refreshTTL)
	if _, err := s.authRepository.CreateRefreshSession(
		ctx, user.ID, refreshHash, expiresAt,
	); err != nil {
		return domain.TokenPair{}, fmt.Errorf("%s: store refresh session: %w", op, err)
	}

	return domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
