### Название проекта: Parrot-Help-Desk


Цель: Реализовать REST API backend для тикет системы HelpDesk


##### Стек:

- **Язык**: `Go`
- **Ядро API**: `chi` + «чистая архитектура»
- **Конфигурация**: `godotenv`, `envconfig`, `viper`
- **База данных**: `PostgreSQL` >= 15
- **Драйвер БД**: `pgx/pgxpool`
- **ORM / Query Builder**: `sqlc`, `jmoiron/sqlx`
- **Миграции**: `golang-migrate/migrate`
- **Валидация**: `go-playground/validator/v10`
- **JWT**: `golang-jwt/jwt/v4`
- **WebSocket**: `nhooyr.io/websocket`
- **Контейнеризация**: `Docker`, `Docker Compose`
- **Логирование**: `slog` (structured), `zerolog` (JSON)
- **Кэширование**: `Redis` >= 7
- **Фоновые задачи**: `asynq` или `machinery`



internal/
├── modules/
│   ├── user/
│   │   ├── domain/
│   │   ├── repository/
│   │   ├── usecase/
│   │   ├── handlers/
│   │   └── routes.go
│   ├── ticket/
│   │   ├── domain/
│   │   ├── repository/
│   │   ├── usecase/
│   │   ├── handlers/
│   │   └── routes.go
│   └── auth/
│       ├── domain/
│       ├── usecase/
│       ├── handlers/
│       └── routes.go
├── delivery/
│   ├── http/
│   │   ├── middleware/
│   │   ├── routes/
│   │   └── server.go
│   └── websocket/
├── pkg/
│   ├── database/
│   ├── redis/
│   ├── jwt/
│   ├── validator/
│   └── logger/
└── app/
    └── app.go