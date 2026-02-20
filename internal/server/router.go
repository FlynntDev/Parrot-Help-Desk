package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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
	r.Use(metricsMiddleware())
	r.Use(recovererMiddleware())
	r.Use(errorOnlyRequestLogger())

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.Method(http.MethodGet, "/metrics", promhttp.Handler())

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
