package transport

import (
	"context"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/google/uuid"
)

type AuthUseCase interface {
	Register(ctx context.Context, email, password string) (uuid.UUID, error)
	Login(ctx context.Context, email, password string) (domain.TokenPair, error)
	Refresh(ctx context.Context, rawRefreshToken string) (domain.TokenPair, error)
	Logout(ctx context.Context, rawRefreshToken string) error
}

type Handler struct {
	auth AuthUseCase
}

func NewHandler(auth AuthUseCase) *Handler {
	return &Handler{auth: auth}
}
