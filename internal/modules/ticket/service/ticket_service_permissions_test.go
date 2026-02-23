package service

import (
	"context"
	"errors"
	"testing"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/domain"
)

type permissionsRepoMock struct {
	tickets map[int]*domain.Ticket
	nextID  int

	messagesByTicket map[int][]domain.TicketMessage
	nextMessageID    int

	lastCreated        *domain.Ticket
	lastUpdated        *domain.Ticket
	lastCreatedMessage *domain.TicketMessage
}

func cloneTicket(ticket *domain.Ticket) *domain.Ticket {
	if ticket == nil {
		return nil
	}

	cloned := *ticket
	if ticket.AssignedTo != nil {
		value := *ticket.AssignedTo
		cloned.AssignedTo = &value
	}
	if ticket.AssignedToName != nil {
		value := *ticket.AssignedToName
		cloned.AssignedToName = &value
	}
	return &cloned
}

func cloneTicketMessage(message *domain.TicketMessage) *domain.TicketMessage {
	if message == nil {
		return nil
	}

	cloned := *message
	return &cloned
}

func (m *permissionsRepoMock) Create(_ context.Context, ticket *domain.Ticket) error {
	if ticket == nil {
		return errors.New("ticket is nil")
	}

	if m.nextID <= 0 {
		m.nextID = 1
	}

	ticket.ID = m.nextID
	m.nextID++

	if m.tickets == nil {
		m.tickets = make(map[int]*domain.Ticket)
	}

	cloned := cloneTicket(ticket)
	m.tickets[ticket.ID] = cloneTicket(ticket)
	m.lastCreated = cloned
	return nil
}

func (m *permissionsRepoMock) GetByID(_ context.Context, id int) (*domain.Ticket, error) {
	ticket, ok := m.tickets[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return cloneTicket(ticket), nil
}

func (m *permissionsRepoMock) GetMany(_ context.Context, _ domain.TicketFilter) ([]domain.Ticket, error) {
	return []domain.Ticket{}, nil
}

func (m *permissionsRepoMock) Count(_ context.Context, _ domain.TicketFilter) (int, error) {
	return 0, nil
}

func (m *permissionsRepoMock) Update(_ context.Context, ticket *domain.Ticket) error {
	if ticket == nil {
		return errors.New("ticket is nil")
	}

	if m.tickets == nil {
		m.tickets = make(map[int]*domain.Ticket)
	}

	if _, ok := m.tickets[ticket.ID]; !ok {
		return errors.New("not found")
	}

	cloned := cloneTicket(ticket)
	m.tickets[ticket.ID] = cloneTicket(ticket)
	m.lastUpdated = cloned
	return nil
}

func (m *permissionsRepoMock) Delete(_ context.Context, _ int) error {
	return nil
}

func (m *permissionsRepoMock) GetMessages(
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

func (m *permissionsRepoMock) CreateMessage(
	_ context.Context,
	ticketID int,
	userID int,
	messageText string,
) (*domain.TicketMessage, error) {
	if m.tickets == nil {
		m.tickets = make(map[int]*domain.Ticket)
	}
	if _, ok := m.tickets[ticketID]; !ok {
		return nil, errors.New("not found")
	}

	if m.messagesByTicket == nil {
		m.messagesByTicket = make(map[int][]domain.TicketMessage)
	}
	if m.nextMessageID <= 0 {
		m.nextMessageID = 1
	}

	created := domain.TicketMessage{
		ID:       m.nextMessageID,
		TicketID: ticketID,
		UserID:   userID,
		UserName: "User",
		UserRole: "user",
		Message:  messageText,
	}
	m.nextMessageID++

	m.messagesByTicket[ticketID] = append(m.messagesByTicket[ticketID], created)
	m.lastCreatedMessage = cloneTicketMessage(&created)

	return cloneTicketMessage(&created), nil
}

func intPtr(value int) *int {
	return &value
}

func stringPtr(value string) *string {
	return &value
}

func TestCreateTicket_UserPriorityForcedToMedium(t *testing.T) {
	repo := &permissionsRepoMock{nextID: 100}
	svc := NewTicketService(repo)

	created, err := svc.CreateTicket(context.Background(), 7, authDomain.RoleUser, domain.CreateTicketRequest{
		Title:       "Printer issue",
		Description: "Paper jam in office printer",
		PriorityID:  3,
		AssignedTo:  intPtr(15),
	})
	if err != nil {
		t.Fatalf("CreateTicket returned error: %v", err)
	}

	if repo.lastCreated == nil {
		t.Fatalf("expected create call to persist ticket")
	}
	if repo.lastCreated.PriorityID != userDefaultPriorityID {
		t.Fatalf("expected priority=%d, got %d", userDefaultPriorityID, repo.lastCreated.PriorityID)
	}
	if repo.lastCreated.AssignedTo != nil {
		t.Fatalf("expected assigned_to=nil for user create, got %#v", repo.lastCreated.AssignedTo)
	}

	if created.PriorityID != userDefaultPriorityID {
		t.Fatalf("expected created priority=%d, got %d", userDefaultPriorityID, created.PriorityID)
	}
	if created.CreatedBy != 7 {
		t.Fatalf("expected created_by=7, got %d", created.CreatedBy)
	}
}

func TestCreateTicket_SupportCanSetPriorityAndAssignee(t *testing.T) {
	repo := &permissionsRepoMock{nextID: 200}
	svc := NewTicketService(repo)

	created, err := svc.CreateTicket(context.Background(), 3, authDomain.RoleSupport, domain.CreateTicketRequest{
		Title:       "VPN access",
		Description: "Need urgent VPN reset",
		PriorityID:  3,
		AssignedTo:  intPtr(12),
	})
	if err != nil {
		t.Fatalf("CreateTicket returned error: %v", err)
	}

	if repo.lastCreated == nil {
		t.Fatalf("expected create call to persist ticket")
	}
	if repo.lastCreated.PriorityID != 3 {
		t.Fatalf("expected priority=3, got %d", repo.lastCreated.PriorityID)
	}
	if repo.lastCreated.AssignedTo == nil || *repo.lastCreated.AssignedTo != 12 {
		t.Fatalf("expected assigned_to=12, got %#v", repo.lastCreated.AssignedTo)
	}
	if created.PriorityID != 3 {
		t.Fatalf("expected created priority=3, got %d", created.PriorityID)
	}
}

func TestUpdateTicket_UserCannotChangePriority(t *testing.T) {
	repo := &permissionsRepoMock{
		tickets: map[int]*domain.Ticket{
			55: {
				ID:          55,
				Title:       "Email issue",
				Description: "Mailbox is unavailable",
				CreatedBy:   7,
				PriorityID:  2,
				StatusID:    1,
			},
		},
	}
	svc := NewTicketService(repo)

	_, err := svc.UpdateTicket(context.Background(), 7, authDomain.RoleUser, 55, domain.UpdateTicketRequest{
		Title:      stringPtr("Email issue updated"),
		PriorityID: intPtr(3),
	})
	if !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("expected ErrAccessDenied, got %v", err)
	}
	if repo.lastUpdated != nil {
		t.Fatalf("expected no update call when user changes priority")
	}
}

func TestUpdateTicket_UserCanEditWithoutPriorityChange(t *testing.T) {
	repo := &permissionsRepoMock{
		tickets: map[int]*domain.Ticket{
			90: {
				ID:          90,
				Title:       "Laptop issue",
				Description: "Battery drains quickly",
				CreatedBy:   4,
				PriorityID:  2,
				StatusID:    1,
			},
		},
	}
	svc := NewTicketService(repo)

	updated, err := svc.UpdateTicket(context.Background(), 4, authDomain.RoleUser, 90, domain.UpdateTicketRequest{
		Description: stringPtr("Battery drains in under an hour"),
		StatusID:    intPtr(4),
	})
	if err != nil {
		t.Fatalf("UpdateTicket returned error: %v", err)
	}

	if repo.lastUpdated == nil {
		t.Fatalf("expected update call to persist ticket")
	}
	if repo.lastUpdated.PriorityID != 2 {
		t.Fatalf("expected priority to remain 2, got %d", repo.lastUpdated.PriorityID)
	}
	if updated.PriorityID != 2 {
		t.Fatalf("expected returned priority to remain 2, got %d", updated.PriorityID)
	}
	if updated.StatusID != 4 {
		t.Fatalf("expected status=4, got %d", updated.StatusID)
	}
}

func TestUpdateTicket_UserCannotSetNonClosedStatus(t *testing.T) {
	repo := &permissionsRepoMock{
		tickets: map[int]*domain.Ticket{
			91: {
				ID:          91,
				Title:       "Network issue",
				Description: "Wi-Fi keeps disconnecting",
				CreatedBy:   4,
				PriorityID:  2,
				StatusID:    1,
			},
		},
	}
	svc := NewTicketService(repo)

	_, err := svc.UpdateTicket(context.Background(), 4, authDomain.RoleUser, 91, domain.UpdateTicketRequest{
		StatusID: intPtr(2),
	})
	if !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("expected ErrAccessDenied, got %v", err)
	}
	if repo.lastUpdated != nil {
		t.Fatalf("expected no update call when user sets non-closed status")
	}
}
