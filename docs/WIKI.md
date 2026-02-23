# Parrot Help Desk - Technical Wiki

## 1. Назначение

Parrot Help Desk - сервис управления заявками (tickets) с JWT-аутентификацией, ролями доступа и мониторингом через Prometheus + Grafana.

## 2. Архитектура

### 2.1 Компоненты

| Компонент | Технология | Назначение | Доступ с хоста |
|---|---|---|---|
| `frontend` | Nginx + static HTML | Веб-интерфейс и reverse proxy к API | `http://localhost:8080` |
| `backend` | Go + chi | REST API, JWT, бизнес-логика, миграции | Нет (internal-only) |
| `postgres` | PostgreSQL 15 | Основная БД | Нет (internal-only) |
| `prometheus` | Prometheus | Сбор метрик backend | Нет (internal-only) |
| `grafana` | Grafana | Визуализация метрик | `http://localhost:3000` |

### 2.2 Схема запросов

1. Клиент обращается к `frontend`.
2. `frontend` отдает UI (`/`, `/login`).
3. `frontend` проксирует API пути `/auth/*`, `/users/*`, `/tickets/*` в `backend:8080`.
4. `prometheus` собирает метрики с `backend:8080/metrics`.
5. `grafana` читает данные из Prometheus datasource.

## 3. Структура репозитория

| Путь | Назначение |
|---|---|
| `cmd/main.go` | Точка входа приложения |
| `internal/app` | Сборка зависимостей приложения |
| `internal/config` | Конфиги и загрузка конфигурации |
| `internal/modules` | Модули `auth`, `user`, `ticket` |
| `internal/server` | HTTP router, middleware, метрики |
| `migrations` | SQL миграции (goose) |
| `frontend` | Контейнеризованный фронтенд и Nginx config |
| `deploy/prometheus` | Конфиг Prometheus |
| `deploy/grafana` | Provisioning и dashboards |
| `docker-compose.yml` | Оркестрация стека |

## 4. Конфигурация приложения

### 4.1 Режимы (`APP_MODE`)

Поддерживаются только 2 режима:

- `local` -> `internal/config/config.local.yaml`
- `prod` -> `internal/config/config.prod.yaml`

Поведение:

- Если `APP_MODE` пустой, используется `local`.
- Любое другое значение вызывает ошибку старта.
- `AUTH_JWT_SECRET` обязателен в любом режиме.
- В `prod` режиме приложение дополнительно пытается читать `.env.prod` (опционально).

### 4.2 Переменные окружения

| Переменная | Где используется | Обязательность |
|---|---|---|
| `APP_MODE` | backend | Рекомендуется (по умолчанию `local`) |
| `POSTGRES_USERNAME` | backend config | Да |
| `POSTGRES_PASSWORD` | backend config | Да |
| `POSTGRES_DBNAME` | backend config | Да |
| `AUTH_JWT_SECRET` | backend auth | Да |
| `POSTGRES_USER` | postgres container | Да для Docker |
| `POSTGRES_DB` | postgres container | Да для Docker |
| `GRAFANA_ADMIN_USER` | env_file (служебно) | Рекомендуется |
| `GRAFANA_ADMIN_PASSWORD` | env_file (служебно) | Рекомендуется |
| `GF_SECURITY_ADMIN_USER` | Grafana admin login | Да для Docker |
| `GF_SECURITY_ADMIN_PASSWORD` | Grafana admin login | Да для Docker |

### 4.3 Файлы окружения

| Файл | Назначение |
|---|---|
| `.env.local` | Локальный запуск backend |
| `.env.prod` | Docker/серверный запуск в режиме `prod` |
| `.env.prod.example` | Шаблон prod env |
| `.env.example` | Универсальный шаблон переменных |

Принцип унификации:

- `local` режим -> `config.local.yaml` + `.env.local`
- `prod` режим -> `config.prod.yaml` + `.env.prod`

## 5. Запуск в Docker (рекомендуется)

### 5.1 Требования

- Docker Desktop / Docker Engine
- Docker Compose v2

### 5.2 Шаги (с нуля)

1. Клонировать репозиторий:

```bash
git clone https://github.com/FlynntDev/Parrot-Help-Desk.git
cd Parrot-Help-Desk
```

2. Создать prod env-файл из шаблона:

```powershell
Copy-Item .env.prod.example .env.prod
```

Linux/macOS:

```bash
cp .env.prod.example .env.prod
```

3. Открыть `.env.prod` и заполнить значения:

- `POSTGRES_USERNAME`
- `POSTGRES_PASSWORD`
- `POSTGRES_DBNAME`
- `POSTGRES_USER`
- `POSTGRES_DB`
- `AUTH_JWT_SECRET`
- `GF_SECURITY_ADMIN_USER`
- `GF_SECURITY_ADMIN_PASSWORD`

4. Поднять стек:

```powershell
docker compose up --build -d
```

5. Проверить состояние:

```powershell
docker compose ps
```

6. Проверить доступность:

- Frontend: `http://localhost:8080`
- Grafana: `http://localhost:3000`

### 5.3 Остановка

```powershell
docker compose down
```

## 6. Локальный запуск backend (без Docker)

### 6.1 Требования

- Go `1.24+`
- PostgreSQL `15+`

### 6.2 Минимальная настройка `.env.local`

```env
APP_MODE=local
POSTGRES_USERNAME=parrot
POSTGRES_PASSWORD=parrot
POSTGRES_DBNAME=parrot_helpdesk
AUTH_JWT_SECRET=change_me
```

### 6.3 Запуск

```powershell
go run ./cmd/main.go
```

### 6.4 Проверка

- `GET http://localhost:8080/healthz`
- `GET http://localhost:8080/metrics`

Примечание: backend не раздает HTML-страницы (`/`, `/login`); UI работает через контейнер `frontend`.

## 7. API и доступ

### 7.1 Публичные endpoints

| Метод | Путь | Описание |
|---|---|---|
| `POST` | `/auth/login` | Логин, выдача `access_token` и `refresh_token` |
| `POST` | `/auth/refresh` | Обновление access token |
| `POST` | `/auth/logout` | Инвалидация refresh token |
| `GET` | `/healthz` | Healthcheck |
| `GET` | `/metrics` | Метрики Prometheus |

### 7.2 Защищенные endpoints (Bearer JWT)

| Метод | Путь | Роли |
|---|---|---|
| `GET` | `/users/me` | `user`, `support`, `admin` |
| `GET` | `/users/me/settings` | `user`, `support`, `admin` |
| `PATCH` | `/users/me/settings` | `user`, `support`, `admin` |
| `GET` | `/users/agents` | `support`, `admin` |
| `GET` | `/users/` | `admin` |
| `POST` | `/users/` | `admin` |
| `GET` | `/users/{id}/` | `admin` |
| `PATCH` | `/users/{id}/` | `admin` |
| `DELETE` | `/users/{id}/` | `admin` |
| `GET` | `/tickets/` | `user`, `support`, `admin` |
| `POST` | `/tickets/` | `user`, `support`, `admin` |
| `GET` | `/tickets/{id}/` | `user`, `support`, `admin` |
| `PATCH` | `/tickets/{id}/` | `user`, `support`, `admin` (с проверкой прав) |
| `DELETE` | `/tickets/{id}/` | `support`, `admin` |

Роли:

- `user`
- `support`
- `admin`

### 7.3 User settings schema (`/users/me/settings`)

Response (`GET`) and success response (`PATCH`):

```json
{
  "user_id": 12,
  "default_scope": "all",
  "default_sort_by": "updated_at",
  "page_size": 10,
  "auto_refresh_sec": 30,
  "interface_language": "ru",
  "created_at": "2026-02-21T18:30:00Z",
  "updated_at": "2026-02-21T18:30:00Z"
}
```

PATCH accepts partial payload. Allowed values:

- `default_scope`: `all`, `my`, `assigned`, `open`, `closed`, `overdue`
- `default_sort_by`: `updated_at`, `created_at`
- `page_size`: `10`, `20`, `50`
- `auto_refresh_sec`: `0`, `15`, `30`, `60`, `120`
- `interface_language`: `ru`, `en`

Notes:

- Per-user timezone is not configurable via API in MVP.
- `user_settings.timezone` is stored in DB, but currently not exposed in API payload.
- Dashboard uses fixed corporate timezone: `Europe/Moscow` (UTC+3).

## 8. Миграции и тестовые данные

- Миграции запускаются автоматически на старте backend.
- Каталог миграций: `migrations`.
- Тестовые данные находятся в единой миграции: `migrations/0007_seed_test_data.sql`.
- По умолчанию seed-миграция применяется автоматически как часть общего `goose.Up`.
- Чтобы исключить тестовые миграции из Docker-образа, добавьте их пути в `.dockerignore`.

Примеры логинов:

- `admin@helpdesk.local`
- `agent1@helpdesk.local`
- `user1@helpdesk.local`

## 9. Мониторинг

### 9.1 Метрики backend

Основные метрики:

- `parrot_http_requests_total`
- `parrot_http_request_duration_seconds`
- стандартные Go runtime метрики (`go_goroutines`, heap, GC)

Лейбл `route` нормализуется через route pattern (например `/tickets/{id}`), а не конкретные ID.

### 9.2 Prometheus

- Конфиг: `deploy/prometheus/prometheus.yml`
- Scrape target: `backend:8080/metrics`
- Интервал: `15s`

### 9.3 Grafana

- Provisioning datasource: `deploy/grafana/provisioning/datasources/prometheus.yml`
- Provisioning dashboards: `deploy/grafana/provisioning/dashboards/dashboard.yml`
- Дашборд: `deploy/grafana/dashboards/parrot-backend-overview.json`

Панели дашборда:

- RPS by route
- HTTP 5xx error rate
- p95 latency by route
- Go goroutines / heap / GC pause

## 10. Тестирование

Запуск unit/integration тестов Go:

```powershell
go test ./...
```

Проверка корректности compose-файла:

```powershell
docker compose config
```

## 11. CI (GitHub Actions) рекомендации

Для CI достаточно режима `APP_MODE=prod` и env-переменных раннера/секретов.

Минимальный набор переменных для backend тестов:

- `APP_MODE=prod`
- `POSTGRES_USERNAME`
- `POSTGRES_PASSWORD`
- `POSTGRES_DBNAME`
- `AUTH_JWT_SECRET`

Практика:

1. Поднимать PostgreSQL как service контейнер в workflow.
2. Передавать секреты через GitHub Secrets.
3. Запускать `go test ./...` на каждый push/PR.

## 12. Диагностика проблем

### 12.1 Частые ошибки

- `invalid APP_MODE ...` -> проверь `APP_MODE`, допустимы только `local` или `prod`.
- `AUTH_JWT_SECRET is required but not set` -> добавь секрет в env.
- Ошибка подключения к БД -> проверь `POSTGRES_*` и доступность Postgres.

### 12.2 Полезные команды

```powershell
docker compose ps
docker compose logs -f backend
docker compose logs -f frontend
docker compose logs -f postgres
docker compose logs -f prometheus
docker compose logs -f grafana
```
