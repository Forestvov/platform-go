package service

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/Forestvov/platform-go/services/auth/internal/security"
	"github.com/google/uuid"
)

type UserStore interface {
	CreateUser(
		ctx context.Context,
		email string,
		passwordHash string,
	) (uuid.UUID, error)
}

type Auth struct {
	users UserStore
}

func NewAuth(users UserStore) *Auth {
	return &Auth{users: users}
}

func (s *Auth) Register(
	ctx context.Context,
	email,
	password string,
) (uuid.UUID, error) {
	const op = "service.Auth.Register"

	email = strings.TrimSpace(email)
	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return uuid.Nil, fmt.Errorf("%s: %w", op, domain.ErrInvalidEmail)
	}
	if len(email) > 254 {
		return uuid.Nil, fmt.Errorf("%s: %w", op, domain.ErrInvalidEmail)
	}
	if password == "" {
		return uuid.Nil, fmt.Errorf("%s: %w", op, domain.ErrEmptyPassword)
	}

	passwordHash, err := security.HashPassword(password)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: hash password: %w", op, err)
	}

	userID, err := s.users.CreateUser(ctx, email, passwordHash)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: create user: %w", op, err)
	}

	return userID, nil
}
