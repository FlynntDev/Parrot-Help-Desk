package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// PublicRoute registers public endpoints.
type PublicRoute interface {
	RegisterPublicRoutes(r chi.Router)
}

// ProtectedRoute registers protected endpoints.
type ProtectedRoute interface {
	RegisterProtectedRoutes(r chi.Router)
}

// RouterConfig contains router dependencies.
type RouterConfig struct {
	AuthMiddleware func(http.Handler) http.Handler
}

// NewRouter builds the main HTTP router.
func NewRouter(
	cfg RouterConfig,
	modules ...any,
) chi.Router {
	r := chi.NewRouter()

	// Global middleware.
	r.Use(middleware.RequestID)
	r.Use(recovererMiddleware())
	r.Use(errorOnlyRequestLogger())

	for _, m := range modules {
		if pub, ok := m.(PublicRoute); ok {
			pub.RegisterPublicRoutes(r)
		}

		if prot, ok := m.(ProtectedRoute); ok {
			r.Group(func(r chi.Router) {
				r.Use(cfg.AuthMiddleware)
				prot.RegisterProtectedRoutes(r)
			})
		}
	}

	return r
}
