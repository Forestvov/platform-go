package service

import (
	"context"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/google/uuid"
)

type AccessTokenSigner interface {
	SignAccessToken(user domain.AuthenticatedUser) (string, error)
}

type AuthRepository interface {
	CreateUser(
		ctx context.Context,
		email,
		passwordHash string,
	) (uuid.UUID, error)
	FindForLogin(
		ctx context.Context,
		email string,
	) (domain.User, error)
	RecordFailedLogin(
		ctx context.Context,
		userID uuid.UUID,
		maxAttempts int,
		lockoutDuration time.Duration,
	) error
	ResetFailedLogins(
		ctx context.Context,
		userID uuid.UUID,
	) error
}

type Auth struct {
	authRepository AuthRepository
	tokenSigner    AccessTokenSigner
}

func NewAuth(
	authRepository AuthRepository,
	tokenSigner AccessTokenSigner,
) *Auth {
	return &Auth{
		authRepository: authRepository,
		tokenSigner:    tokenSigner,
	}
}
