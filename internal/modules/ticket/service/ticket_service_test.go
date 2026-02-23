package service

import (
	"context"
	"testing"
	"time"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/domain"
)

type serviceRepoMock struct {
	lastGetManyFilter domain.TicketFilter
	lastCountFilter   domain.TicketFilter

	tickets []domain.Ticket
	total   int

	getManyErr error
	countErr   error
}

func (m *serviceRepoMock) Create(_ context.Context, _ *domain.Ticket) error {
	return nil
}

func (m *serviceRepoMock) GetByID(_ context.Context, _ int) (*domain.Ticket, error) {
	return nil, nil
}

func (m *serviceRepoMock) GetMany(_ context.Context, filter domain.TicketFilter) ([]domain.Ticket, error) {
	m.lastGetManyFilter = filter
	if m.getManyErr != nil {
		return nil, m.getManyErr
	}
	return m.tickets, nil
}

func (m *serviceRepoMock) Count(_ context.Context, filter domain.TicketFilter) (int, error) {
	m.lastCountFilter = filter
	if m.countErr != nil {
		return 0, m.countErr
	}
	return m.total, nil
}

func (m *serviceRepoMock) Update(_ context.Context, _ *domain.Ticket) error {
	return nil
}

func (m *serviceRepoMock) Delete(_ context.Context, _ int) error {
	return nil
}

func (m *serviceRepoMock) GetMessages(_ context.Context, _ int) ([]domain.TicketMessage, error) {
	return []domain.TicketMessage{}, nil
}

func (m *serviceRepoMock) CreateMessage(
	_ context.Context,
	_ int,
	_ int,
	_ string,
) (*domain.TicketMessage, error) {
	return nil, nil
}

func TestGetTickets_UserAssignedScopeAppliesCreatedAndAssignedFilters(t *testing.T) {
	repo := &serviceRepoMock{
		tickets: []domain.Ticket{
			{
				ID:        10,
				Title:     "Printer issue",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
		total: 1,
	}
	svc := NewTicketService(repo)

	tickets, total, err := svc.GetTickets(context.Background(), 7, authDomain.RoleUser, domain.TicketListRequest{
		Limit:       10,
		Offset:      0,
		Scope:       domain.TicketScopeAssigned,
		SearchQuery: "printer",
		SortBy:      domain.TicketSortByUpdatedAt,
		SortOrder:   domain.TicketOrderDesc,
	})
	if err != nil {
		t.Fatalf("GetTickets returned error: %v", err)
	}

	if len(tickets) != 1 {
		t.Fatalf("expected 1 ticket, got %d", len(tickets))
	}
	if total != 1 {
		t.Fatalf("expected total=1, got %d", total)
	}

	filter := repo.lastGetManyFilter
	if filter.CreatedByUser == nil || *filter.CreatedByUser != 7 {
		t.Fatalf("expected CreatedByUser=7, got %#v", filter.CreatedByUser)
	}
	if filter.AssignedToUser == nil || *filter.AssignedToUser != 7 {
		t.Fatalf("expected AssignedToUser=7, got %#v", filter.AssignedToUser)
	}
	if filter.SearchQuery != "printer" {
		t.Fatalf("expected SearchQuery=printer, got %q", filter.SearchQuery)
	}
	if filter.SortBy != domain.TicketSortByUpdatedAt {
		t.Fatalf("expected SortBy=%s, got %s", domain.TicketSortByUpdatedAt, filter.SortBy)
	}
	if filter.SortOrder != domain.TicketOrderDesc {
		t.Fatalf("expected SortOrder=%s, got %s", domain.TicketOrderDesc, filter.SortOrder)
	}
}

func TestGetTickets_OverdueScopeSetsDefaultHoursWhenMissing(t *testing.T) {
	repo := &serviceRepoMock{
		tickets: []domain.Ticket{},
		total:   0,
	}
	svc := NewTicketService(repo)

	_, _, err := svc.GetTickets(context.Background(), 3, authDomain.RoleSupport, domain.TicketListRequest{
		Limit:        20,
		Offset:       0,
		Scope:        domain.TicketScopeOverdue,
		SortBy:       domain.TicketSortByUpdatedAt,
		SortOrder:    domain.TicketOrderDesc,
		OverdueHours: 0,
	})
	if err != nil {
		t.Fatalf("GetTickets returned error: %v", err)
	}

	filter := repo.lastGetManyFilter
	if !filter.OnlyOverdue {
		t.Fatalf("expected OnlyOverdue=true")
	}
	if filter.OverdueHours != 48 {
		t.Fatalf("expected OverdueHours=48, got %d", filter.OverdueHours)
	}
	if filter.CreatedByUser != nil {
		t.Fatalf("expected CreatedByUser=nil for support overdue scope, got %#v", filter.CreatedByUser)
	}
}

func TestGetTickets_UserAllScopeStillRestrictedByOwner(t *testing.T) {
	repo := &serviceRepoMock{
		tickets: []domain.Ticket{},
		total:   0,
	}
	svc := NewTicketService(repo)

	_, _, err := svc.GetTickets(context.Background(), 15, authDomain.RoleUser, domain.TicketListRequest{
		Limit:     5,
		Offset:    0,
		Scope:     domain.TicketScopeAll,
		SortBy:    domain.TicketSortByCreatedAt,
		SortOrder: domain.TicketOrderAsc,
	})
	if err != nil {
		t.Fatalf("GetTickets returned error: %v", err)
	}

	filter := repo.lastGetManyFilter
	if filter.CreatedByUser == nil || *filter.CreatedByUser != 15 {
		t.Fatalf("expected CreatedByUser=15 for user scope=all, got %#v", filter.CreatedByUser)
	}
	if filter.AssignedToUser != nil {
		t.Fatalf("expected AssignedToUser=nil, got %#v", filter.AssignedToUser)
	}
	if filter.SortBy != domain.TicketSortByCreatedAt {
		t.Fatalf("expected SortBy=created_at, got %s", filter.SortBy)
	}
	if filter.SortOrder != domain.TicketOrderAsc {
		t.Fatalf("expected SortOrder=asc, got %s", filter.SortOrder)
	}
}

func TestGetTickets_StatusScopesSetExpectedFlags(t *testing.T) {
	tests := []struct {
		name       string
		scope      string
		expectOpen bool
		expectDone bool
	}{
		{
			name:       "open scope",
			scope:      domain.TicketScopeOpen,
			expectOpen: true,
			expectDone: false,
		},
		{
			name:       "closed scope",
			scope:      domain.TicketScopeClosed,
			expectOpen: false,
			expectDone: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &serviceRepoMock{
				tickets: []domain.Ticket{},
				total:   0,
			}
			svc := NewTicketService(repo)

			_, _, err := svc.GetTickets(context.Background(), 2, authDomain.RoleSupport, domain.TicketListRequest{
				Limit:     10,
				Offset:    0,
				Scope:     tt.scope,
				SortBy:    domain.TicketSortByUpdatedAt,
				SortOrder: domain.TicketOrderDesc,
			})
			if err != nil {
				t.Fatalf("GetTickets returned error: %v", err)
			}

			filter := repo.lastGetManyFilter
			if filter.OnlyOpen != tt.expectOpen {
				t.Fatalf("expected OnlyOpen=%v, got %v", tt.expectOpen, filter.OnlyOpen)
			}
			if filter.OnlyClosed != tt.expectDone {
				t.Fatalf("expected OnlyClosed=%v, got %v", tt.expectDone, filter.OnlyClosed)
			}
		})
	}
}
