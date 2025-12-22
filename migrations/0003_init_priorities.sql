-- +goose Up
CREATE TABLE priorities (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    priority INT NOT NULL DEFAULT 1
);

INSERT INTO priorities (name, priority) VALUES
    ('low', 1),
    ('medium', 2),
    ('hight', 3);

-- +goose Down
DROP TABLE priorities;
