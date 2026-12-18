package httpserver

import "net/http"

type Route struct {
	Method      string
	Path        string
	Handler     http.HandlerFunc
	Middlewares []Middleware
}

func (r Route) WithMiddleware() http.Handler {
	return ChainMiddleware(
		r.Handler,
		r.Middlewares...,
	)
}
