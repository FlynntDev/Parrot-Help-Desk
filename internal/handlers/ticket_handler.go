package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type TicketHandler struct{}

func NewTicketHandler(service interface{}) *TicketHandler {
	return &TicketHandler{}
}

func (h *TicketHandler) RegisterRoutes(r chi.Router) {
	r.Get("/tickets", h.List)
	r.Post("/tickets", h.Create)
}

func (h *TicketHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("list tickets"))
}

func (h *TicketHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("create ticket"))
}
