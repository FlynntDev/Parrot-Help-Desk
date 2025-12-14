-- +goose Up
-- Это down-миграция, которая удаляет тестовые данные

-- Удаляем сообщения тестовых тикетов
DELETE FROM ticket_messages WHERE ticket_id IN (
    SELECT t.id FROM tickets t
    JOIN users u ON t.created_by = u.id
    WHERE u.email LIKE '%@helpdesk.local'
);

-- Удаляем тестовые тикеты
DELETE FROM tickets WHERE created_by IN (
    SELECT id FROM users WHERE email LIKE '%@helpdesk.local'
);

-- Удаляем тестовых пользователей (кроме стандартных, если они есть)
DELETE FROM users WHERE email LIKE '%@helpdesk.local';

-- +goose StatementEnd