package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
	authMiddleware "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/middleware"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/domain"
	ticketService "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/service"
	"github.com/go-chi/chi/v5"
)

type handlerRepoMock struct {
	lastGetManyFilter domain.TicketFilter

	tickets          []domain.Ticket
	total            int
	ticketsByID      map[int]*domain.Ticket
	messagesByTicket map[int][]domain.TicketMessage
	nextMessageID    int
}

func (m *handlerRepoMock) Create(_ context.Context, _ *domain.Ticket) error {
	return nil
}

func (m *handlerRepoMock) GetByID(_ context.Context, id int) (*domain.Ticket, error) {
	if m.ticketsByID != nil {
		if ticket, ok := m.ticketsByID[id]; ok {
			cloned := *ticket
			return &cloned, nil
		}
	}

	for _, ticket := range m.tickets {
		if ticket.ID == id {
			cloned := ticket
			return &cloned, nil
		}
	}

	return nil, errors.New("not found")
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

func (m *handlerRepoMock) GetMessages(
	_ context.Context,
	ticketID int,
) ([]domain.TicketMessage, error) {
	source := m.messagesByTicket[ticketID]
	messages := make([]domain.TicketMessage, 0, len(source))
	for _, message := range source {
		messages = append(messages, message)
	}
	return messages, nil
}

func (m *handlerRepoMock) CreateMessage(
	_ context.Context,
	ticketID int,
	userID int,
	messageText string,
) (*domain.TicketMessage, error) {
	if m.nextMessageID <= 0 {
		m.nextMessageID = 1
	}
	if m.messagesByTicket == nil {
		m.messagesByTicket = make(map[int][]domain.TicketMessage)
	}

	message := domain.TicketMessage{
		ID:       m.nextMessageID,
		TicketID: ticketID,
		UserID:   userID,
		UserName: "Agent",
		UserRole: "support",
		Message:  messageText,
	}
	m.nextMessageID++
	m.messagesByTicket[ticketID] = append(m.messagesByTicket[ticketID], message)

	cloned := message
	return &cloned, nil
}

func withUser(req *http.Request, id int, role string) *http.Request {
	ctx := authMiddleware.WithUser(req.Context(), &authDomain.UserContext{
		ID:   id,
		Role: role,
	})
	return req.WithContext(ctx)
}

func withTicketID(req *http.Request, ticketID string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", ticketID)
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx)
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

func TestGetTicketMessages_ReturnsMessagesForAllowedUser(t *testing.T) {
	repo := &handlerRepoMock{
		ticketsByID: map[int]*domain.Ticket{
			10: {
				ID:        10,
				CreatedBy: 5,
			},
		},
		messagesByTicket: map[int][]domain.TicketMessage{
			10: {
				{
					ID:       1,
					TicketID: 10,
					UserID:   5,
					Message:  "Need help",
				},
			},
		},
	}
	svc := ticketService.NewTicketService(repo)
	h := NewTicketHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/tickets/10/messages", nil)
	req = withUser(req, 5, authDomain.RoleUser)
	req = withTicketID(req, "10")
	rr := httptest.NewRecorder()

	h.GetTicketMessages(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp struct {
		Messages []domain.TicketMessage `json:"messages"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(resp.Messages))
	}
}

func TestCreateTicketMessage_CreatesMessage(t *testing.T) {
	repo := &handlerRepoMock{
		ticketsByID: map[int]*domain.Ticket{
			21: {
				ID:        21,
				CreatedBy: 9,
			},
		},
	}
	svc := ticketService.NewTicketService(repo)
	h := NewTicketHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/tickets/21/messages", strings.NewReader(`{"message":"reply text"}`))
	req.Header.Set("Content-Type", "application/json")
	req = withUser(req, 9, authDomain.RoleUser)
	req = withTicketID(req, "21")
	rr := httptest.NewRecorder()

	h.CreateTicketMessage(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rr.Code)
	}

	var message domain.TicketMessage
	if err := json.Unmarshal(rr.Body.Bytes(), &message); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if message.Message != "reply text" {
		t.Fatalf("expected message text, got %q", message.Message)
	}
}
