package transport

import (
	"encoding/json"
	"net/http"
	"strings"
)

type logoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Logout(rw http.ResponseWriter, r *http.Request) {
	const op = "transport.Handler.Logout"
	_ = op // TODO: использовать при подключении логгера

	r.Body = http.MaxBytesReader(rw, r.Body, 16*1024)
	defer r.Body.Close()

	var req logoutRequest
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

	if err := h.auth.Logout(r.Context(), req.RefreshToken); err != nil {
		http.Error(rw, "internal server error", http.StatusInternalServerError)
		return
	}

	rw.WriteHeader(http.StatusNoContent)
}
