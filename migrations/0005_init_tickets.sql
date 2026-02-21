-- +goose Up
CREATE TABLE tickets (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    created_by INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    assigned_to INT REFERENCES users(id) ON DELETE SET NULL,
    priority_id INT NOT NULL REFERENCES priorities(id) ON DELETE RESTRICT,
    status_id INT NOT NULL REFERENCES statuses(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tickets_created_by ON tickets(created_by);
CREATE INDEX idx_tickets_assigned_to ON tickets(assigned_to);
CREATE INDEX idx_tickets_priority_id ON tickets(priority_id);
CREATE INDEX idx_tickets_status_id ON tickets(status_id);
CREATE INDEX idx_tickets_updated_at ON tickets(updated_at DESC);
CREATE INDEX idx_tickets_created_by_updated_at ON tickets(created_by, updated_at DESC);
CREATE INDEX idx_tickets_assigned_to_updated_at ON tickets(assigned_to, updated_at DESC);
CREATE INDEX idx_tickets_created_at ON tickets(created_at DESC);
CREATE INDEX idx_tickets_created_by_created_at ON tickets(created_by, created_at DESC);
CREATE INDEX idx_tickets_assigned_to_created_at ON tickets(assigned_to, created_at DESC);

-- +goose Down
DROP TABLE tickets;
