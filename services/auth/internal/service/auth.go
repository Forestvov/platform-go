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
	CreateRefreshSession(
		ctx context.Context,
		userID uuid.UUID,
		tokenHash string,
		expiresAt time.Time,
	) (uuid.UUID, error)
	RotateRefreshSession(
		ctx context.Context,
		oldTokenHash string,
		newTokenHash string,
		newExpiresAt time.Time,
	) (domain.AuthenticatedUser, error)
	RevokeRefreshSession(
		ctx context.Context,
		tokenHash string,
	) error
}

type Auth struct {
	authRepository AuthRepository
	tokenSigner    AccessTokenSigner
	refreshTTL     time.Duration
}

func NewAuth(
	authRepository AuthRepository,
	tokenSigner AccessTokenSigner,
	refreshTTL time.Duration,
) *Auth {
	return &Auth{
		authRepository: authRepository,
		tokenSigner:    tokenSigner,
		refreshTTL:     refreshTTL,
	}
}
