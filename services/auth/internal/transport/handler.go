package transport

import (
	"context"

	"github.com/google/uuid"
)

type AuthUseCase interface {
	Register(ctx context.Context, email, password string) (uuid.UUID, error)
	Login(ctx context.Context, email, password string) (string, error)
}

type Handler struct {
	auth AuthUseCase
}

func NewHandler(auth AuthUseCase) *Handler {
	return &Handler{auth: auth}
}
