-- +goose Up
-- Заполнение таблиц тестовыми данными

-- 1. Заполняем пользователей (пароль для всех: 123456 - bcrypt hash)
-- Примечание: у всех пользователей для теста пароль одинаковый: 123456 имеет захешированный вид 
INSERT INTO users (email, password, name, role_id) VALUES
('admin@helpdesk.local', '$2a$12$dRDUZH/egsKnQrKsVjMBquGu7jmUcdi2YqxI3xkrV7RbOhxRNZee6', 'Администратор Системы', (SELECT id FROM roles WHERE name = 'admin')),
('agent1@helpdesk.local', '$2a$12$dRDUZH/egsKnQrKsVjMBquGu7jmUcdi2YqxI3xkrV7RbOhxRNZee6', 'Агент Поддержки 1', (SELECT id FROM roles WHERE name = 'support')),
('agent2@helpdesk.local', '$2a$12$dRDUZH/egsKnQrKsVjMBquGu7jmUcdi2YqxI3xkrV7RbOhxRNZee6', 'Агент Поддержки 2', (SELECT id FROM roles WHERE name = 'support')),
('user1@helpdesk.local', '$2a$12$dRDUZH/egsKnQrKsVjMBquGu7jmUcdi2YqxI3xkrV7RbOhxRNZee6', 'Иван Петров', (SELECT id FROM roles WHERE name = 'user')),
('user2@helpdesk.local', '$2a$12$dRDUZH/egsKnQrKsVjMBquGu7jmUcdi2YqxI3xkrV7RbOhxRNZee6', 'Мария Сидорова', (SELECT id FROM roles WHERE name = 'user')),
('user3@helpdesk.local', '$2a$12$dRDUZH/egsKnQrKsVjMBquGu7jmUcdi2YqxI3xkrV7RbOhxRNZee6', 'Алексей Иванов', (SELECT id FROM roles WHERE name = 'user'))
RETURNING id, email;

-- 2. Заполняем тикеты
WITH inserted_tickets AS (
    INSERT INTO tickets (title, description, created_by, assigned_to, category_id, status_id) VALUES
    ('Не работает вход в систему', 'При попытке входа выдает ошибку 500. Проблема возникает с 10:00 утра.', 
      (SELECT id FROM users WHERE email = 'user1@helpdesk.local'),
      (SELECT id FROM users WHERE email = 'agent1@helpdesk.local'),
      (SELECT id FROM categories WHERE name = 'hight'),
      (SELECT id FROM statuses WHERE name = 'in_progress')),
      
    ('Медленная работа приложения', 'Приложение очень медленно открывает тикеты. Особенно заметно с 14:00 до 18:00.', 
      (SELECT id FROM users WHERE email = 'user2@helpdesk.local'),
      (SELECT id FROM users WHERE email = 'agent1@helpdesk.local'),
      (SELECT id FROM categories WHERE name = 'medium'),
      (SELECT id FROM statuses WHERE name = 'new')),
      
    ('Проблема с печатью отчетов', 'При попытке распечатать отчет система выдает пустую страницу. Нужно срочно исправить.', 
      (SELECT id FROM users WHERE email = 'user3@helpdesk.local'),
      (SELECT id FROM users WHERE email = 'agent2@helpdesk.local'),
      (SELECT id FROM categories WHERE name = 'hight'),
      (SELECT id FROM statuses WHERE name = 'waiting')),
      
    ('Добавить новое поле в форму', 'Нужно добавить поле "Приоритет" в форму создания тикета. Это важно для бизнеса.', 
      (SELECT id FROM users WHERE email = 'user1@helpdesk.local'),
      NULL,
      (SELECT id FROM categories WHERE name = 'low'),
      (SELECT id FROM statuses WHERE name = 'new')),
      
    ('Ошибка в мобильной версии', 'На мобильных устройствах кнопка "Отправить" не работает в Safari.', 
      (SELECT id FROM users WHERE email = 'user2@helpdesk.local'),
      (SELECT id FROM users WHERE email = 'agent2@helpdesk.local'),
      (SELECT id FROM categories WHERE name = 'medium'),
      (SELECT id FROM statuses WHERE name = 'in_progress')),
      
    ('Закрытый тикет для примера', 'Этот тикет уже решен и закрыт. Используется для демонстрации.', 
      (SELECT id FROM users WHERE email = 'user3@helpdesk.local'),
      (SELECT id FROM users WHERE email = 'agent1@helpdesk.local'),
      (SELECT id FROM categories WHERE name = 'low'),
      (SELECT id FROM statuses WHERE name = 'closed'))
    RETURNING id, title
)
SELECT id, title FROM inserted_tickets;

-- 3. Заполняем сообщения в тикетах
INSERT INTO ticket_messages (ticket_id, user_id, message) VALUES
-- Сообщения для первого тикета
((SELECT id FROM tickets WHERE title = 'Не работает вход в систему' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'user1@helpdesk.local'),
 'Здравствуйте! Не могу войти в систему с утра. Выдает ошибку 500.'),
 
((SELECT id FROM tickets WHERE title = 'Не работает вход в систему' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'agent1@helpdesk.local'),
 'Добрый день! Проверил лог-файлы. Вижу проблему с базой данных. Работаю над решением.'),
 
((SELECT id FROM tickets WHERE title = 'Не работает вход в систему' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'user1@helpdesk.local'),
 'Спасибо! Буду ждать.'),

-- Сообщение для второго тикета
((SELECT id FROM tickets WHERE title = 'Медленная работа приложения' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'user2@helpdesk.local'),
 'Приложение тормозит. Особенно вечером. Можно это как-то исправить?'),

-- Сообщения для третьего тикета
((SELECT id FROM tickets WHERE title = 'Проблема с печатью отчетов' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'user3@helpdesk.local'),
 'СРОЧНО! Не могу распечатать отчет для руководства!'),
 
((SELECT id FROM tickets WHERE title = 'Проблема с печатью отчетов' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'agent2@helpdesk.local'),
 'Получил ваше сообщение. Проверяю настройки принтера. Нужна дополнительная информация - какой именно отчет?'),

-- Сообщения для пятого тикета
((SELECT id FROM tickets WHERE title = 'Ошибка в мобильной версии' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'user2@helpdesk.local'),
 'На iPhone в Safari не работает отправка форм.'),
 
((SELECT id FROM tickets WHERE title = 'Ошибка в мобильной версии' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'agent2@helpdesk.local'),
 'Спасибо за сообщение! Воспроизвел проблему. Исправлю в ближайшем обновлении.'),

-- Сообщения для шестого тикета
((SELECT id FROM tickets WHERE title = 'Закрытый тикет для примера' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'user3@helpdesk.local'),
 'Была проблема с отображением иконок.'),
 
((SELECT id FROM tickets WHERE title = 'Закрытый тикет для примера' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'agent1@helpdesk.local'),
 'Исправил проблему с иконками в версии 2.1.3.'),
 
((SELECT id FROM tickets WHERE title = 'Закрытый тикет для примера' ORDER BY id LIMIT 1),
 (SELECT id FROM users WHERE email = 'user3@helpdesk.local'),
 'Спасибо! Все работает отлично!');

-- +goose Down
-- Удаляем тестовые данные

DELETE FROM ticket_messages WHERE ticket_id IN (
    SELECT t.id FROM tickets t
    JOIN users u ON t.created_by = u.id
    WHERE u.email LIKE '%@helpdesk.local'
);

DELETE FROM tickets WHERE created_by IN (
    SELECT id FROM users WHERE email LIKE '%@helpdesk.local'
);

DELETE FROM users WHERE email LIKE '%@helpdesk.local';