package domain

import "time"

type TicketMessage struct {
	ID        int       `json:"id" db:"id"`
	TicketID  int       `json:"ticket_id" db:"ticket_id"`
	UserID    int       `json:"user_id" db:"user_id"`
	UserName  string    `json:"user_name" db:"user_name"`
	UserRole  string    `json:"user_role" db:"user_role"`
	Message   string    `json:"message" db:"message"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateTicketMessageRequest struct {
	Message string `json:"message" validate:"required,min=1"`
}
