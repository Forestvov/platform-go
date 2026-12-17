package transport

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) JWKS(rw http.ResponseWriter, _ *http.Request) {
	const op = "transport.Handler.JWKS"
	_ = op // TODO: использовать при подключении логгера

	body, err := json.Marshal(h.jwksProvider.PublicJWKS())
	if err != nil {
		http.Error(rw, "internal server error", http.StatusInternalServerError)
		return
	}

	rw.Header().Set("Content-Type", "application/jwk-set+json")
	rw.Header().Set("Cache-Control", "public, max-age=300")
	rw.WriteHeader(http.StatusOK)
	_, _ = rw.Write(body)
}
