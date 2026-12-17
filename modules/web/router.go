// Package web owns the routing engine for BESCOM's parallel HTTP stack.
package web

import "github.com/go-chi/chi/v5"

// Router owns one Chi mux. Build routes before serving requests.
// The zero value is not initialized. Use NewRouter.
type Router struct {
	chiRouter *chi.Mux
}

// NewRouter returns an independent router with no routes or middleware.
func NewRouter() *Router {
	return &Router{chiRouter: chi.NewRouter()}
}
