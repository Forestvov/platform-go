package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
	"github.com/google/uuid"
)

type AuthService interface {
	Register(
		ctx context.Context,
		email string,
		password string,
	) (uuid.UUID, error)
}

type Handler struct {
	auth AuthService
}

func NewHandler(auth AuthService) *Handler {
	return &Handler{auth: auth}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerResponse struct {
	UserID string `json:"user_id"`
}

func (h *Handler) Register(rw http.ResponseWriter, r *http.Request) {
	const op = "api.Handler.Register"
	_ = op // TODO будет использоваться при подключении логгера

	r.Body = http.MaxBytesReader(rw, r.Body, 16*1024)
	defer r.Body.Close()

	var req registerRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		http.Error(rw, "invalid request body", http.StatusBadRequest)
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	userID, err := h.auth.Register(
		r.Context(),
		req.Email,
		req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidEmail),
			errors.Is(err, domain.ErrEmptyPassword):
			http.Error(rw, "invalid registration data", http.StatusBadRequest)
		case errors.Is(err, domain.ErrEmailAlreadyExists):
			http.Error(rw, "email already registered", http.StatusConflict)
		default:
			http.Error(rw, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(rw).Encode(registerResponse{UserID: userID.String()})
}
