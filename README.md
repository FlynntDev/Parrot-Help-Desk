# Parrot Help Desk

Система Help Desk с backend на Go, отдельным frontend-контейнером и мониторингом.

## Цели проекта

- Реализовать рабочий REST API для управления заявками (tickets)
- Поддержать JWT-аутентификацию и ролевую модель доступа (`user`, `support`, `admin`)
- Обеспечить простой запуск в любом окружении через Docker Compose
- Добавить базовый мониторинг приложения (Prometheus + Grafana)
- Подготовить проект к развитию через CI и расширение тестов

## Состав проекта

- Backend API: Go + chi
- Frontend: Nginx + static HTML
- База данных: PostgreSQL 15
- Мониторинг: Prometheus + Grafana

## Режимы конфигурации

- `APP_MODE=local` -> `internal/config/config.local.yaml`
- `APP_MODE=prod` -> `internal/config/config.prod.yaml`

Если `APP_MODE` не задан, используется `local`.

## Запуск в Docker (локальный деплой)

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

3. Заполнить `.env.prod` своими значениями.

4. Запустить контейнеры:

```powershell
docker compose up --build -d
```

5. Открыть:

- Frontend: `http://localhost:8080`
- Grafana: `http://localhost:3000`

## Тестовые данные (seed)

Тестовые данные лежат в единой миграции `migrations/0007_seed_test_data.sql` и применяются автоматически вместе с остальными миграциями.

Если нужно исключить тестовые данные из Docker-образа, добавьте файл в `.dockerignore`, например:

```gitignore
migrations/0007_seed_test_data.sql
```

## TODO

- Добавить GitHub Actions (lint + `go test ./...` на каждый push/PR)
- Увеличить покрытие тестами модулей `auth`, `user`, `ticket`
- Усилить production-hardening (HTTP timeouts, SSL для миграций, контроль seed-данных)
- Стандартизировать формат ошибок API
- Расширить UI и сценарии работы с тикетами

## Полная техническая документация

[WIKI](docs/WIKI.md)
