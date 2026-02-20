-- +goose Up
CREATE INDEX IF NOT EXISTS idx_tickets_updated_at ON tickets(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_tickets_created_by_updated_at ON tickets(created_by, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_tickets_assigned_to_updated_at ON tickets(assigned_to, updated_at DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_tickets_assigned_to_updated_at;
DROP INDEX IF EXISTS idx_tickets_created_by_updated_at;
DROP INDEX IF EXISTS idx_tickets_updated_at;
