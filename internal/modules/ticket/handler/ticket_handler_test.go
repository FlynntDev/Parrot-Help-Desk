package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
	authMiddleware "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/middleware"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/domain"
	ticketService "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/service"
)

type handlerRepoMock struct {
	lastGetManyFilter domain.TicketFilter

	tickets []domain.Ticket
	total   int
}

func (m *handlerRepoMock) Create(_ context.Context, _ *domain.Ticket) error {
	return nil
}

func (m *handlerRepoMock) GetByID(_ context.Context, _ int) (*domain.Ticket, error) {
	return nil, nil
}

func (m *handlerRepoMock) GetMany(_ context.Context, filter domain.TicketFilter) ([]domain.Ticket, error) {
	m.lastGetManyFilter = filter
	return m.tickets, nil
}

func (m *handlerRepoMock) Count(_ context.Context, _ domain.TicketFilter) (int, error) {
	return m.total, nil
}

func (m *handlerRepoMock) Update(_ context.Context, _ *domain.Ticket) error {
	return nil
}

func (m *handlerRepoMock) Delete(_ context.Context, _ int) error {
	return nil
}

func withUser(req *http.Request, id int, role string) *http.Request {
	ctx := authMiddleware.WithUser(req.Context(), &authDomain.UserContext{
		ID:   id,
		Role: role,
	})
	return req.WithContext(ctx)
}

func TestGetTickets_InvalidSortByReturnsBadRequest(t *testing.T) {
	repo := &handlerRepoMock{}
	svc := ticketService.NewTicketService(repo)
	h := NewTicketHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/tickets?sort_by=unknown", nil)
	req = withUser(req, 1, authDomain.RoleSupport)
	rr := httptest.NewRecorder()

	h.GetTickets(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}
}

func TestGetTickets_InvalidOverdueHoursReturnsBadRequest(t *testing.T) {
	repo := &handlerRepoMock{}
	svc := ticketService.NewTicketService(repo)
	h := NewTicketHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/tickets?overdue_hours=0", nil)
	req = withUser(req, 1, authDomain.RoleSupport)
	rr := httptest.NewRecorder()

	h.GetTickets(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}
}

func TestGetTickets_ValidQueryMapsToFilterAndResponse(t *testing.T) {
	now := time.Now()
	repo := &handlerRepoMock{
		tickets: []domain.Ticket{
			{
				ID:          11,
				Title:       "Printer issue",
				Description: "Paper jam",
				CreatedBy:   2,
				PriorityID:  2,
				Priority:    "medium",
				StatusID:    1,
				Status:      "new",
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
		total: 1,
	}
	svc := ticketService.NewTicketService(repo)
	h := NewTicketHandler(svc)

	req := httptest.NewRequest(
		http.MethodGet,
		"/tickets?limit=7&offset=14&scope=assigned&sort_by=created_at&order=asc&q=printer&overdue_hours=72",
		nil,
	)
	req = withUser(req, 5, authDomain.RoleSupport)
	rr := httptest.NewRecorder()

	h.GetTickets(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	if repo.lastGetManyFilter.Limit != 7 {
		t.Fatalf("expected limit=7, got %d", repo.lastGetManyFilter.Limit)
	}
	if repo.lastGetManyFilter.Offset != 14 {
		t.Fatalf("expected offset=14, got %d", repo.lastGetManyFilter.Offset)
	}
	if repo.lastGetManyFilter.SortBy != domain.TicketSortByCreatedAt {
		t.Fatalf("expected sort_by=created_at, got %s", repo.lastGetManyFilter.SortBy)
	}
	if repo.lastGetManyFilter.SortOrder != domain.TicketOrderAsc {
		t.Fatalf("expected order=asc, got %s", repo.lastGetManyFilter.SortOrder)
	}
	if repo.lastGetManyFilter.SearchQuery != "printer" {
		t.Fatalf("expected q=printer, got %q", repo.lastGetManyFilter.SearchQuery)
	}
	if repo.lastGetManyFilter.AssignedToUser == nil || *repo.lastGetManyFilter.AssignedToUser != 5 {
		t.Fatalf("expected assigned_to filter=5, got %#v", repo.lastGetManyFilter.AssignedToUser)
	}
	if repo.lastGetManyFilter.OverdueHours != 72 {
		t.Fatalf("expected overdue_hours=72, got %d", repo.lastGetManyFilter.OverdueHours)
	}

	var resp struct {
		Tickets []domain.Ticket `json:"tickets"`
		Total   int             `json:"total"`
		Limit   int             `json:"limit"`
		Offset  int             `json:"offset"`
		Scope   string          `json:"scope"`
		SortBy  string          `json:"sort_by"`
		Order   string          `json:"order"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Total != 1 {
		t.Fatalf("expected total=1, got %d", resp.Total)
	}
	if resp.Limit != 7 || resp.Offset != 14 {
		t.Fatalf("unexpected paging in response: limit=%d offset=%d", resp.Limit, resp.Offset)
	}
	if resp.Scope != domain.TicketScopeAssigned {
		t.Fatalf("expected scope=assigned, got %s", resp.Scope)
	}
	if resp.SortBy != domain.TicketSortByCreatedAt {
		t.Fatalf("expected sort_by=created_at, got %s", resp.SortBy)
	}
	if resp.Order != domain.TicketOrderAsc {
		t.Fatalf("expected order=asc, got %s", resp.Order)
	}
	if len(resp.Tickets) != 1 {
		t.Fatalf("expected 1 ticket in response, got %d", len(resp.Tickets))
	}
}

func TestGetTickets_ClosedScopeSetsClosedFilter(t *testing.T) {
	repo := &handlerRepoMock{
		tickets: []domain.Ticket{},
		total:   0,
	}
	svc := ticketService.NewTicketService(repo)
	h := NewTicketHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/tickets?scope=closed", nil)
	req = withUser(req, 2, authDomain.RoleSupport)
	rr := httptest.NewRecorder()

	h.GetTickets(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	if !repo.lastGetManyFilter.OnlyClosed {
		t.Fatalf("expected OnlyClosed=true")
	}
	if repo.lastGetManyFilter.OnlyOpen {
		t.Fatalf("expected OnlyOpen=false")
	}
}
