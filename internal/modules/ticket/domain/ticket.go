package domain

import "time"

type Ticket struct {
	ID          int       `json:"id" db:"id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	CreatedBy   int       `json:"created_by" db:"created_by"`
	CreatedByName string  `json:"created_by_name" db:"created_by_name"`
	AssignedTo  *int      `json:"assigned_to,omitempty" db:"assigned_to"`
	AssignedToName *string `json:"assigned_to_name,omitempty" db:"assigned_to_name"`
	PriorityID  int       `json:"priority_id" db:"priority_id"`
	Priority    string    `json:"priority" db:"priority_name"`
	StatusID    int       `json:"status_id" db:"status_id"`
	Status      string    `json:"status" db:"status_name"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type CreateTicketRequest struct {
	Title       string `json:"title" validate:"required,min=3"`
	Description string `json:"description" validate:"required,min=5"`
	PriorityID  int    `json:"priority_id" validate:"required,min=1"`
	AssignedTo  *int   `json:"assigned_to" validate:"omitempty,min=1"`
}

type UpdateTicketRequest struct {
	Title       *string `json:"title" validate:"omitempty,min=3"`
	Description *string `json:"description" validate:"omitempty,min=5"`
	PriorityID  *int    `json:"priority_id" validate:"omitempty,min=1"`
	StatusID    *int    `json:"status_id" validate:"omitempty,min=1"`
	AssignedTo  *int    `json:"assigned_to" validate:"omitempty,min=1"`
}

type TicketFilter struct {
	Limit         int
	Offset        int
	CreatedByUser *int
}
