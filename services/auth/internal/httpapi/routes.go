package httpapi

import (
	"net/http"

	"github.com/Forestvov/platform-go/services/auth/internal/httpserver"
)

// APIRoutes returns authentication endpoints mounted under /api/v1.
func (h *Handler) APIRoutes(
	loginMiddlewares ...httpserver.Middleware,
) []httpserver.Route {
	return []httpserver.Route{
		{
			Method:  http.MethodPost,
			Path:    "/auth/register",
			Handler: h.Register,
		},
		{
			Method:      http.MethodPost,
			Path:        "/auth/login",
			Handler:     h.Login,
			Middlewares: loginMiddlewares,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/refresh",
			Handler: h.Refresh,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/logout",
			Handler: h.Logout,
		},
	}
}

// PublicRoutes returns unauthenticated endpoints outside the versioned API.
func (h *Handler) PublicRoutes() []httpserver.Route {
	return []httpserver.Route{
		{
			Method:  http.MethodGet,
			Path:    "/.well-known/jwks.json",
			Handler: h.JWKS,
		},
	}
}
