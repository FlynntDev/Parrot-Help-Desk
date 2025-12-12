-- +goose Up
CREATE TABLE statuses (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

INSERT INTO statuses (name)
VALUES 
    ('new'),
    ('in_progress'),
    ('waiting'),
    ('closed');

-- +goose Down
DROP TABLE statuses;
