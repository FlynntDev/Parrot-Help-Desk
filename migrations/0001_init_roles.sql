-- +goose Up
CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

INSERT INTO roles (name)
VALUES 
    ('user'),
    ('support'),
    ('admin');

-- +goose Down
DROP TABLE roles;
