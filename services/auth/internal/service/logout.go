package service

import (
	"context"
	"fmt"

	"github.com/Forestvov/platform-go/services/auth/internal/security"
)

func (s *Auth) Logout(
	ctx context.Context,
	rawRefreshToken string,
) error {
	const op = "service.Auth.Logout"

	tokenHash := security.HashRefreshToken(rawRefreshToken)
	if err := s.authRepository.RevokeRefreshSession(ctx, tokenHash); err != nil {
		return fmt.Errorf("%s: revoke refresh session: %w", op, err)
	}

	return nil
}
