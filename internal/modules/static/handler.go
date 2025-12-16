package static

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type StaticHandler struct{}

func New() *StaticHandler {
	return &StaticHandler{}
}

func (h *StaticHandler) RegisterPublicRoutes(r chi.Router) {
	// login page
	r.Get("/login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "internal/static/login.html")
	})
}
