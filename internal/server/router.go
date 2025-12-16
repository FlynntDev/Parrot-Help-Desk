package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

//
// Контракты регистрации маршрутов
//

// PublicRoute — публичные маршруты (например /auth/*)
type PublicRoute interface {
	RegisterPublicRoutes(r chi.Router)
}

// ProtectedRoute — защищённые маршруты (JWT обязателен)
type ProtectedRoute interface {
	RegisterProtectedRoutes(r chi.Router)
}

// RouterConfig — зависимости роутера
type RouterConfig struct {
	AuthMiddleware func(http.Handler) http.Handler
}

// NewRouter — главный HTTP router приложения
func NewRouter(
	cfg RouterConfig,
	modules ...any,
) chi.Router {

	r := chi.NewRouter()

	// Глобальные middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	for _, m := range modules {

		// Публичные маршруты
		if pub, ok := m.(PublicRoute); ok {
			pub.RegisterPublicRoutes(r)
		}

		// Защищённые маршруты
		if prot, ok := m.(ProtectedRoute); ok {
			r.Group(func(r chi.Router) {
				r.Use(cfg.AuthMiddleware)
				prot.RegisterProtectedRoutes(r)
			})
		}
	}

	return r
}
