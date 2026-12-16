package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Forestvov/platform-go/services/auth/core/domain"
)

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Refresh(rw http.ResponseWriter, r *http.Request) {
	const op = "transport.Handler.Refresh"
	_ = op // TODO: использовать при подключении логгера

	r.Body = http.MaxBytesReader(rw, r.Body, 16*1024)
	defer r.Body.Close()

	var req refreshRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		http.Error(rw, "invalid request body", http.StatusBadRequest)
		return
	}

	req.RefreshToken = strings.TrimSpace(req.RefreshToken)
	if req.RefreshToken == "" {
		http.Error(rw, "invalid request body", http.StatusBadRequest)
		return
	}

	tokens, err := h.auth.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRefreshToken) ||
			errors.Is(err, domain.ErrRefreshTokenReuse) {
			http.Error(rw, "invalid refresh token", http.StatusUnauthorized)
		} else {
			http.Error(rw, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(rw).Encode(loginResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    "Bearer",
	})
}
