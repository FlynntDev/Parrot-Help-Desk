package service

import (
	"context"
	"errors"
	"testing"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/domain"
)

func TestCreateTicketMessage_UserCanReplyToOwnTicket(t *testing.T) {
	repo := &permissionsRepoMock{
		tickets: map[int]*domain.Ticket{
			17: {
				ID:        17,
				CreatedBy: 7,
			},
		},
	}
	svc := NewTicketService(repo)

	created, err := svc.CreateTicketMessage(context.Background(), 7, authDomain.RoleUser, 17, domain.CreateTicketMessageRequest{
		Message: "  Please help  ",
	})
	if err != nil {
		t.Fatalf("CreateTicketMessage returned error: %v", err)
	}

	if created == nil {
		t.Fatalf("expected created message")
	}
	if created.Message != "Please help" {
		t.Fatalf("expected trimmed message, got %q", created.Message)
	}
	if repo.lastCreatedMessage == nil {
		t.Fatalf("expected repository CreateMessage call")
	}
	if repo.lastCreatedMessage.Message != "Please help" {
		t.Fatalf("expected persisted trimmed message, got %q", repo.lastCreatedMessage.Message)
	}
}

func TestCreateTicketMessage_UserCannotReplyToForeignTicket(t *testing.T) {
	repo := &permissionsRepoMock{
		tickets: map[int]*domain.Ticket{
			25: {
				ID:        25,
				CreatedBy: 3,
			},
		},
	}
	svc := NewTicketService(repo)

	_, err := svc.CreateTicketMessage(context.Background(), 7, authDomain.RoleUser, 25, domain.CreateTicketMessageRequest{
		Message: "Need update",
	})
	if !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("expected ErrAccessDenied, got %v", err)
	}
	if repo.lastCreatedMessage != nil {
		t.Fatalf("expected no repository CreateMessage call")
	}
}

func TestCreateTicketMessage_RejectsBlankMessage(t *testing.T) {
	repo := &permissionsRepoMock{
		tickets: map[int]*domain.Ticket{
			30: {
				ID:        30,
				CreatedBy: 9,
			},
		},
	}
	svc := NewTicketService(repo)

	_, err := svc.CreateTicketMessage(context.Background(), 9, authDomain.RoleUser, 30, domain.CreateTicketMessageRequest{
		Message: "   ",
	})
	if !errors.Is(err, ErrInvalidTicketMessage) {
		t.Fatalf("expected ErrInvalidTicketMessage, got %v", err)
	}
}

func TestGetTicketMessages_SupportCanReadAnyTicket(t *testing.T) {
	repo := &permissionsRepoMock{
		tickets: map[int]*domain.Ticket{
			11: {
				ID:        11,
				CreatedBy: 4,
			},
		},
		messagesByTicket: map[int][]domain.TicketMessage{
			11: {
				{
					ID:       1,
					TicketID: 11,
					UserID:   4,
					Message:  "Initial request",
				},
				{
					ID:       2,
					TicketID: 11,
					UserID:   2,
					Message:  "Working on it",
				},
			},
		},
	}
	svc := NewTicketService(repo)

	messages, err := svc.GetTicketMessages(context.Background(), 2, authDomain.RoleSupport, 11)
	if err != nil {
		t.Fatalf("GetTicketMessages returned error: %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(messages))
	}
}
