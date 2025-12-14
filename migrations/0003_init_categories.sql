-- +goose Up
CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    priority INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO categories (name, priority) VALUES
    ('low', 1),
    ('medium', 2),
    ('hight', 3);

-- +goose Down
DROP TABLE categories;
