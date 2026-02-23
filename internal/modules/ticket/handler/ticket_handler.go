package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
	authMiddleware "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/middleware"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/domain"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type TicketHandler struct {
	service  *service.TicketService
	validate *validator.Validate
}

func NewTicketHandler(service *service.TicketService) *TicketHandler {
	return &TicketHandler{
		service:  service,
		validate: validator.New(),
	}
}

func (h *TicketHandler) RegisterProtectedRoutes(r chi.Router) {
	r.Route("/tickets", func(r chi.Router) {
		r.Get("/", h.GetTickets)
		r.Post("/", h.CreateTicket)

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetTicketByID)
			r.Get("/messages", h.GetTicketMessages)
			r.Post("/messages", h.CreateTicketMessage)
			r.Patch("/", h.UpdateTicket)
			r.With(authMiddleware.RequireRole(authDomain.RoleSupport, authDomain.RoleAdmin)).Delete("/", h.DeleteTicket)
		})
	})
}

func (h *TicketHandler) CreateTicket(w http.ResponseWriter, r *http.Request) {
	user, ok := authMiddleware.FromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req domain.CreateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ticket, err := h.service.CreateTicket(r.Context(), user.ID, user.Role, req)
	if err != nil {
		if err == service.ErrAccessDenied {
			http.Error(w, "access denied", http.StatusForbidden)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(ticket)
}

func (h *TicketHandler) GetTicketByID(w http.ResponseWriter, r *http.Request) {
	user, ok := authMiddleware.FromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ticket id", http.StatusBadRequest)
		return
	}

	ticket, err := h.service.GetTicketByID(r.Context(), user.ID, user.Role, id)
	if err != nil {
		switch err {
		case service.ErrTicketNotFound:
			http.Error(w, "ticket not found", http.StatusNotFound)
		case service.ErrAccessDenied:
			http.Error(w, "access denied", http.StatusForbidden)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(ticket)
}

func (h *TicketHandler) GetTickets(w http.ResponseWriter, r *http.Request) {
	user, ok := authMiddleware.FromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	limit := 10
	offset := 0

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if parsed, err := strconv.Atoi(offsetStr); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	sortBy := domain.TicketSortByUpdatedAt
	if sortByRaw := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sort_by"))); sortByRaw != "" {
		switch sortByRaw {
		case domain.TicketSortByCreatedAt, domain.TicketSortByUpdatedAt:
			sortBy = sortByRaw
		default:
			http.Error(w, "invalid sort_by", http.StatusBadRequest)
			return
		}
	}

	sortOrder := domain.TicketOrderDesc
	if sortOrderRaw := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("order"))); sortOrderRaw != "" {
		switch sortOrderRaw {
		case domain.TicketOrderAsc, domain.TicketOrderDesc:
			sortOrder = sortOrderRaw
		default:
			http.Error(w, "invalid order", http.StatusBadRequest)
			return
		}
	}

	scope := domain.TicketScopeAll
	if scopeRaw := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("scope"))); scopeRaw != "" {
		switch scopeRaw {
		case domain.TicketScopeAll, domain.TicketScopeMy, domain.TicketScopeAssigned, domain.TicketScopeOverdue, domain.TicketScopeOpen, domain.TicketScopeClosed:
			scope = scopeRaw
		default:
			http.Error(w, "invalid scope", http.StatusBadRequest)
			return
		}
	}

	overdueHours := 48
	if overdueHoursStr := strings.TrimSpace(r.URL.Query().Get("overdue_hours")); overdueHoursStr != "" {
		parsed, err := strconv.Atoi(overdueHoursStr)
		if err != nil || parsed <= 0 {
			http.Error(w, "invalid overdue_hours", http.StatusBadRequest)
			return
		}
		overdueHours = parsed
	}

	searchQuery := strings.TrimSpace(r.URL.Query().Get("q"))

	tickets, total, err := h.service.GetTickets(r.Context(), user.ID, user.Role, domain.TicketListRequest{
		Limit:        limit,
		Offset:       offset,
		Scope:        scope,
		SearchQuery:  searchQuery,
		SortBy:       sortBy,
		SortOrder:    sortOrder,
		OverdueHours: overdueHours,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := map[string]any{
		"tickets": tickets,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
		"scope":   scope,
		"sort_by": sortBy,
		"order":   sortOrder,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *TicketHandler) GetTicketMessages(w http.ResponseWriter, r *http.Request) {
	user, ok := authMiddleware.FromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ticket id", http.StatusBadRequest)
		return
	}

	messages, err := h.service.GetTicketMessages(r.Context(), user.ID, user.Role, id)
	if err != nil {
		switch err {
		case service.ErrTicketNotFound:
			http.Error(w, "ticket not found", http.StatusNotFound)
		case service.ErrAccessDenied:
			http.Error(w, "access denied", http.StatusForbidden)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"messages": messages,
	})
}

func (h *TicketHandler) CreateTicketMessage(w http.ResponseWriter, r *http.Request) {
	user, ok := authMiddleware.FromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ticket id", http.StatusBadRequest)
		return
	}

	var req domain.CreateTicketMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	message, err := h.service.CreateTicketMessage(r.Context(), user.ID, user.Role, id, req)
	if err != nil {
		switch err {
		case service.ErrTicketNotFound:
			http.Error(w, "ticket not found", http.StatusNotFound)
		case service.ErrAccessDenied:
			http.Error(w, "access denied", http.StatusForbidden)
		case service.ErrInvalidTicketMessage:
			http.Error(w, "message is required", http.StatusBadRequest)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(message)
}

func (h *TicketHandler) UpdateTicket(w http.ResponseWriter, r *http.Request) {
	user, ok := authMiddleware.FromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ticket id", http.StatusBadRequest)
		return
	}

	var req domain.UpdateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ticket, err := h.service.UpdateTicket(r.Context(), user.ID, user.Role, id, req)
	if err != nil {
		if err == service.ErrTicketNotFound {
			http.Error(w, "ticket not found", http.StatusNotFound)
			return
		}
		if err == service.ErrAccessDenied {
			http.Error(w, "access denied", http.StatusForbidden)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(ticket)
}

func (h *TicketHandler) DeleteTicket(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ticket id", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteTicket(r.Context(), id); err != nil {
		if err == service.ErrTicketNotFound {
			http.Error(w, "ticket not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
