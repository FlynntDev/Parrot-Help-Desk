package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/modules/ticket/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TicketRepository interface {
	Create(ctx context.Context, ticket *domain.Ticket) error
	GetByID(ctx context.Context, id int) (*domain.Ticket, error)
	GetMany(ctx context.Context, filter domain.TicketFilter) ([]domain.Ticket, error)
	Count(ctx context.Context, filter domain.TicketFilter) (int, error)
	Update(ctx context.Context, ticket *domain.Ticket) error
	Delete(ctx context.Context, id int) error
	GetMessages(ctx context.Context, ticketID int) ([]domain.TicketMessage, error)
	CreateMessage(ctx context.Context, ticketID int, userID int, message string) (*domain.TicketMessage, error)
}

type ticketRepository struct {
	pool *pgxpool.Pool
}

func NewTicketRepository(pool *pgxpool.Pool) TicketRepository {
	return &ticketRepository{pool: pool}
}

func (r *ticketRepository) Create(ctx context.Context, ticket *domain.Ticket) error {
	query := `
		INSERT INTO tickets (
			title,
			description,
			created_by,
			assigned_to,
			priority_id,
			status_id
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			(SELECT id FROM statuses WHERE name = 'new')
		)
		RETURNING id, created_at, updated_at
	`

	return r.pool.QueryRow(
		ctx,
		query,
		ticket.Title,
		ticket.Description,
		ticket.CreatedBy,
		ticket.AssignedTo,
		ticket.PriorityID,
	).Scan(&ticket.ID, &ticket.CreatedAt, &ticket.UpdatedAt)
}

func (r *ticketRepository) GetByID(ctx context.Context, id int) (*domain.Ticket, error) {
	query := `
		SELECT
			t.id,
			t.title,
			t.description,
			t.created_by,
			uc.name AS created_by_name,
			t.assigned_to,
			ua.name AS assigned_to_name,
			t.priority_id,
			p.name AS priority_name,
			t.status_id,
			s.name AS status_name,
			t.created_at,
			t.updated_at
		FROM tickets t
		JOIN users uc ON uc.id = t.created_by
		LEFT JOIN users ua ON ua.id = t.assigned_to
		JOIN priorities p ON p.id = t.priority_id
		JOIN statuses s ON s.id = t.status_id
		WHERE t.id = $1
		LIMIT 1
	`

	var ticket domain.Ticket
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&ticket.ID,
		&ticket.Title,
		&ticket.Description,
		&ticket.CreatedBy,
		&ticket.CreatedByName,
		&ticket.AssignedTo,
		&ticket.AssignedToName,
		&ticket.PriorityID,
		&ticket.Priority,
		&ticket.StatusID,
		&ticket.Status,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("ticket with id %d not found", id)
		}
		return nil, fmt.Errorf("get ticket by id: %w", err)
	}

	return &ticket, nil
}

func buildTicketWhere(filter domain.TicketFilter) (string, []any) {
	where := make([]string, 0, 6)
	args := make([]any, 0, 8)
	argPos := 1

	if filter.CreatedByUser != nil {
		where = append(where, fmt.Sprintf("t.created_by = $%d", argPos))
		args = append(args, *filter.CreatedByUser)
		argPos++
	}

	if filter.AssignedToUser != nil {
		where = append(where, fmt.Sprintf("t.assigned_to = $%d", argPos))
		args = append(args, *filter.AssignedToUser)
		argPos++
	}

	if filter.OnlyOverdue {
		overdueHours := filter.OverdueHours
		if overdueHours <= 0 {
			overdueHours = 48
		}

		where = append(where, fmt.Sprintf("t.updated_at <= NOW() - ($%d * INTERVAL '1 hour')", argPos))
		args = append(args, overdueHours)
		argPos++
		where = append(where, "s.name <> 'closed'")
	}

	if filter.OnlyOpen {
		where = append(where, "s.name <> 'closed'")
	}

	if filter.OnlyClosed {
		where = append(where, "s.name = 'closed'")
	}

	search := strings.TrimSpace(filter.SearchQuery)
	if search != "" {
		if searchID, err := strconv.Atoi(search); err == nil && searchID > 0 {
			where = append(where, fmt.Sprintf("(t.id = $%d OR t.title ILIKE $%d)", argPos, argPos+1))
			args = append(args, searchID, "%"+search+"%")
			argPos += 2
		} else {
			where = append(where, fmt.Sprintf("t.title ILIKE $%d", argPos))
			args = append(args, "%"+search+"%")
			argPos++
		}
	}

	if len(where) == 0 {
		return "", args
	}

	return " WHERE " + strings.Join(where, " AND "), args
}

func (r *ticketRepository) GetMany(ctx context.Context, filter domain.TicketFilter) ([]domain.Ticket, error) {
	whereClause, args := buildTicketWhere(filter)

	limit := filter.Limit
	if limit <= 0 {
		limit = 10
	}

	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := `
		SELECT
			t.id,
			t.title,
			t.description,
			t.created_by,
			uc.name AS created_by_name,
			t.assigned_to,
			ua.name AS assigned_to_name,
			t.priority_id,
			p.name AS priority_name,
			t.status_id,
			s.name AS status_name,
			t.created_at,
			t.updated_at
		FROM tickets t
		JOIN users uc ON uc.id = t.created_by
		LEFT JOIN users ua ON ua.id = t.assigned_to
		JOIN priorities p ON p.id = t.priority_id
		JOIN statuses s ON s.id = t.status_id
	`
	query += whereClause

	sortBy := "t.updated_at"
	if filter.SortBy == domain.TicketSortByCreatedAt {
		sortBy = "t.created_at"
	}

	sortOrder := "DESC"
	idSortOrder := "DESC"
	if strings.EqualFold(filter.SortOrder, domain.TicketOrderAsc) {
		sortOrder = "ASC"
		idSortOrder = "ASC"
	}

	query += fmt.Sprintf(
		" ORDER BY %s %s, t.id %s LIMIT $%d OFFSET $%d",
		sortBy,
		sortOrder,
		idSortOrder,
		len(args)+1,
		len(args)+2,
	)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get tickets: %w", err)
	}
	defer rows.Close()

	tickets := make([]domain.Ticket, 0, limit)
	for rows.Next() {
		var ticket domain.Ticket
		if err := rows.Scan(
			&ticket.ID,
			&ticket.Title,
			&ticket.Description,
			&ticket.CreatedBy,
			&ticket.CreatedByName,
			&ticket.AssignedTo,
			&ticket.AssignedToName,
			&ticket.PriorityID,
			&ticket.Priority,
			&ticket.StatusID,
			&ticket.Status,
			&ticket.CreatedAt,
			&ticket.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan ticket: %w", err)
		}

		tickets = append(tickets, ticket)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tickets: %w", err)
	}

	return tickets, nil
}

func (r *ticketRepository) Count(ctx context.Context, filter domain.TicketFilter) (int, error) {
	whereClause, args := buildTicketWhere(filter)
	query := "SELECT COUNT(*) FROM tickets t JOIN statuses s ON s.id = t.status_id"
	query += whereClause

	var count int
	err := r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count tickets: %w", err)
	}

	return count, nil
}

func (r *ticketRepository) Update(ctx context.Context, ticket *domain.Ticket) error {
	query := `
		UPDATE tickets
		SET
			title = $1,
			description = $2,
			assigned_to = $3,
			priority_id = $4,
			status_id = $5,
			updated_at = NOW()
		WHERE id = $6
		RETURNING updated_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		ticket.Title,
		ticket.Description,
		ticket.AssignedTo,
		ticket.PriorityID,
		ticket.StatusID,
		ticket.ID,
	).Scan(&ticket.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("ticket with id %d not found", ticket.ID)
		}
		return fmt.Errorf("update ticket: %w", err)
	}

	return nil
}

func (r *ticketRepository) Delete(ctx context.Context, id int) error {
	result, err := r.pool.Exec(ctx, "DELETE FROM tickets WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete ticket: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("ticket with id %d not found", id)
	}

	return nil
}

func (r *ticketRepository) GetMessages(ctx context.Context, ticketID int) ([]domain.TicketMessage, error) {
	query := `
		SELECT
			tm.id,
			tm.ticket_id,
			tm.user_id,
			u.name AS user_name,
			r.name AS user_role,
			tm.message,
			tm.created_at
		FROM ticket_messages tm
		JOIN users u ON u.id = tm.user_id
		JOIN roles r ON r.id = u.role_id
		WHERE tm.ticket_id = $1
		ORDER BY tm.created_at ASC, tm.id ASC
	`

	rows, err := r.pool.Query(ctx, query, ticketID)
	if err != nil {
		return nil, fmt.Errorf("get ticket messages: %w", err)
	}
	defer rows.Close()

	messages := make([]domain.TicketMessage, 0, 8)
	for rows.Next() {
		var message domain.TicketMessage
		if err := rows.Scan(
			&message.ID,
			&message.TicketID,
			&message.UserID,
			&message.UserName,
			&message.UserRole,
			&message.Message,
			&message.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan ticket message: %w", err)
		}
		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate ticket messages: %w", err)
	}

	return messages, nil
}

func (r *ticketRepository) CreateMessage(
	ctx context.Context,
	ticketID int,
	userID int,
	message string,
) (*domain.TicketMessage, error) {
	query := `
		WITH updated_ticket AS (
			UPDATE tickets
			SET updated_at = NOW()
			WHERE id = $1
			RETURNING id
		),
		inserted_message AS (
			INSERT INTO ticket_messages (ticket_id, user_id, message)
			SELECT $1, $2, $3
			FROM updated_ticket
			RETURNING id, ticket_id, user_id, message, created_at
		)
		SELECT
			im.id,
			im.ticket_id,
			im.user_id,
			u.name AS user_name,
			r.name AS user_role,
			im.message,
			im.created_at
		FROM inserted_message im
		JOIN users u ON u.id = im.user_id
		JOIN roles r ON r.id = u.role_id
	`

	var created domain.TicketMessage
	err := r.pool.QueryRow(ctx, query, ticketID, userID, message).Scan(
		&created.ID,
		&created.TicketID,
		&created.UserID,
		&created.UserName,
		&created.UserRole,
		&created.Message,
		&created.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("ticket with id %d not found", ticketID)
		}
		return nil, fmt.Errorf("create ticket message: %w", err)
	}

	return &created, nil
}
