package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/Forestvov/platform-go/services/auth/internal/security"
)

const (
	maxLoginAttempts   = 10
	loginLockoutPeriod = 15 * time.Minute
)

func (s *Auth) Authenticate(
	ctx context.Context,
	email string,
	password string,
) (domain.AuthenticatedUser, error) {
	const op = "service.Auth.Authenticate"

	user, err := s.authRepository.FindForLogin(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return domain.AuthenticatedUser{}, fmt.Errorf(
				"%s: %w", op, domain.ErrInvalidCredentials,
			)
		}
		return domain.AuthenticatedUser{}, fmt.Errorf("%s: find user: %w", op, err)
	}

	if user.AccountStatus != domain.AccountStatusActive ||
		(user.LockedUntil != nil && time.Now().Before(*user.LockedUntil)) {
		return domain.AuthenticatedUser{}, fmt.Errorf(
			"%s: %w", op, domain.ErrInvalidCredentials,
		)
	}

	passwordMatches, err := security.VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf(
			"%s: verify password: %w", op, err,
		)
	}

	if !passwordMatches {
		if err := s.authRepository.RecordFailedLogin(
			ctx, user.ID, maxLoginAttempts, loginLockoutPeriod,
		); err != nil {
			return domain.AuthenticatedUser{}, fmt.Errorf(
				"%s: record failed login: %w", op, err,
			)
		}
		return domain.AuthenticatedUser{}, fmt.Errorf(
			"%s: %w", op, domain.ErrInvalidCredentials,
		)
	}

	if err := s.authRepository.ResetFailedLogins(ctx, user.ID); err != nil {
		return domain.AuthenticatedUser{}, fmt.Errorf(
			"%s: reset failed logins: %w", op, err,
		)
	}

	return domain.AuthenticatedUser{
		ID:    user.ID,
		Roles: user.Roles,
	}, nil
}
