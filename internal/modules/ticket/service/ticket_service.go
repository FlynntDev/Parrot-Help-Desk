package service

import (
	"context"
	"errors"
	"strings"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/domain"
	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/repository"
)

var (
	ErrTicketNotFound       = errors.New("ticket not found")
	ErrAccessDenied         = errors.New("access denied")
	ErrInvalidTicketMessage = errors.New("ticket message is required")
)

type TicketService struct {
	repo repository.TicketRepository
}

const userDefaultPriorityID = 2
const ticketStatusClosedID = 4

func NewTicketService(repo repository.TicketRepository) *TicketService {
	return &TicketService{repo: repo}
}

func (s *TicketService) CreateTicket(
	ctx context.Context,
	userID int,
	role string,
	req domain.CreateTicketRequest,
) (*domain.Ticket, error) {
	normalizedRole := strings.ToLower(strings.TrimSpace(role))
	priorityID := req.PriorityID
	assignedTo := req.AssignedTo

	switch normalizedRole {
	case authDomain.RoleUser:
		priorityID = userDefaultPriorityID
		assignedTo = nil
	case authDomain.RoleSupport, authDomain.RoleAdmin:
	default:
		return nil, ErrAccessDenied
	}

	ticket := &domain.Ticket{
		Title:       req.Title,
		Description: req.Description,
		CreatedBy:   userID,
		AssignedTo:  assignedTo,
		PriorityID:  priorityID,
	}

	if err := s.repo.Create(ctx, ticket); err != nil {
		return nil, err
	}

	created, err := s.repo.GetByID(ctx, ticket.ID)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *TicketService) GetTicketByID(
	ctx context.Context,
	userID int,
	role string,
	ticketID int,
) (*domain.Ticket, error) {
	ticket, err := s.repo.GetByID(ctx, ticketID)
	if err != nil {
		return nil, ErrTicketNotFound
	}

	normalizedRole := strings.ToLower(strings.TrimSpace(role))
	if normalizedRole == authDomain.RoleUser && ticket.CreatedBy != userID {
		return nil, ErrAccessDenied
	}

	return ticket, nil
}

func (s *TicketService) GetTicketMessages(
	ctx context.Context,
	userID int,
	role string,
	ticketID int,
) ([]domain.TicketMessage, error) {
	if _, err := s.GetTicketByID(ctx, userID, role, ticketID); err != nil {
		return nil, err
	}

	messages, err := s.repo.GetMessages(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (s *TicketService) CreateTicketMessage(
	ctx context.Context,
	userID int,
	role string,
	ticketID int,
	req domain.CreateTicketMessageRequest,
) (*domain.TicketMessage, error) {
	if strings.TrimSpace(req.Message) == "" {
		return nil, ErrInvalidTicketMessage
	}

	if _, err := s.GetTicketByID(ctx, userID, role, ticketID); err != nil {
		return nil, err
	}

	created, err := s.repo.CreateMessage(ctx, ticketID, userID, strings.TrimSpace(req.Message))
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *TicketService) GetTickets(
	ctx context.Context,
	userID int,
	role string,
	req domain.TicketListRequest,
) ([]domain.Ticket, int, error) {
	filter := domain.TicketFilter{
		Limit:        req.Limit,
		Offset:       req.Offset,
		SearchQuery:  req.SearchQuery,
		SortBy:       req.SortBy,
		SortOrder:    req.SortOrder,
		OverdueHours: req.OverdueHours,
	}

	normalizedRole := strings.ToLower(strings.TrimSpace(role))
	if normalizedRole == authDomain.RoleUser {
		filter.CreatedByUser = &userID
	}

	switch strings.ToLower(strings.TrimSpace(req.Scope)) {
	case domain.TicketScopeMy:
		filter.CreatedByUser = &userID
	case domain.TicketScopeAssigned:
		filter.AssignedToUser = &userID
	case domain.TicketScopeOverdue:
		filter.OnlyOverdue = true
	case domain.TicketScopeOpen:
		filter.OnlyOpen = true
	case domain.TicketScopeClosed:
		filter.OnlyClosed = true
	default:
	}

	if filter.OnlyOverdue && filter.OverdueHours <= 0 {
		filter.OverdueHours = 48
	}

	tickets, err := s.repo.GetMany(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return tickets, total, nil
}

func (s *TicketService) UpdateTicket(
	ctx context.Context,
	userID int,
	role string,
	ticketID int,
	req domain.UpdateTicketRequest,
) (*domain.Ticket, error) {
	existing, err := s.repo.GetByID(ctx, ticketID)
	if err != nil {
		return nil, ErrTicketNotFound
	}

	normalizedRole := strings.ToLower(strings.TrimSpace(role))
	switch normalizedRole {
	case authDomain.RoleUser:
		if existing.CreatedBy != userID {
			return nil, ErrAccessDenied
		}
		if req.AssignedTo != nil {
			return nil, ErrAccessDenied
		}
		if req.PriorityID != nil {
			return nil, ErrAccessDenied
		}
		if req.StatusID != nil && *req.StatusID != existing.StatusID && *req.StatusID != ticketStatusClosedID {
			return nil, ErrAccessDenied
		}
	case authDomain.RoleSupport, authDomain.RoleAdmin:
	default:
		return nil, ErrAccessDenied
	}

	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.PriorityID != nil {
		existing.PriorityID = *req.PriorityID
	}
	if req.StatusID != nil {
		existing.StatusID = *req.StatusID
	}
	if req.AssignedTo != nil {
		existing.AssignedTo = req.AssignedTo
	}

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	updated, err := s.repo.GetByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *TicketService) DeleteTicket(ctx context.Context, ticketID int) error {
	if err := s.repo.Delete(ctx, ticketID); err != nil {
		return ErrTicketNotFound
	}
	return nil
}
