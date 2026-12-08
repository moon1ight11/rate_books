# Rate Books API

Backend-сервис для ведения читательского дневника: пользователи добавляют книги,
ставят оценки, ведут статистику чтения; администраторы управляют книгами,
авторами и жанрами.

## Содержание
- [Возможности](#возможности)
- [Технологический стек](#технологический-стек)
- [Архитектура](#архитектура)
- [Быстрый старт](#быстрый-старт)
- [Переменные окружения](#переменные-окружения)
- [Запуск в Docker](#запуск-в-docker)
- [Godoc-документация](#godoc-документация)
- [API](#api)
- [Особенности реализации](#особенности-реализации)
- [Структура проекта](#структура-проекта)

## Возможности
- **Аутентификация** — JWT в HttpOnly cookie + CSRF-защита мутирующих запросов.
- **Пользователи** — регистрация, вход, обновление профиля, смена пароля, удаление.
- **Книги** — CRUD, жанры, обложки, автоматическая загрузка обложек из Open Library и Google Books.
- **Авторы** — CRUD, слияние дубликатов.
- **Личная библиотека** — статусы `want_to_read` / `read`, оценки 1–10, комментарии, фильтры и сортировки.
- **Статистика** — личная (по годам, жанрам, авторам) и административная.
- **Ролевая модель** — пользователь (`is_admin = false`) и администратор.

## Технологический стек
- **Go 1.26**
- **HTTP-роутер** — go-chi/chi
- **PostgreSQL 17.5**, драйвер jackc/pgx
- **Миграции** — pressly/goose (встроены в бинарник через `embed`)
- **JWT** — golang-jwt, **bcrypt** — хеширование паролей
- **Конфигурация** — переменные окружения (`.env` для Docker Compose)
- **Логирование** — собственный структурированный логгер (`pkg/logger`)
- **Контейнеризация** — Docker + Docker Compose

## Архитектура
Слоистое разделение (Clean Architecture):

- **Handler** (`internal/api/handlers`) — HTTP-слой, декодирование запросов и формирование ответов.
- **Middleware** (`internal/api/middlewares`) — auth, CSRF, CORS, request-id, логирование, recover.
- **Service** (`internal/services/*`) — бизнес-логика и координация транзакций.
- **Repository** (`internal/repos/*`) — доступ к PostgreSQL; репозитории работают через
  контекст транзакции, поэтому операции внутри `TxManager.WithTx` выполняются атомарно.
- **Domain** (`internal/models`) — модели предметной области.
- **Ошибки** (`internal/apperr`) — типизированные прикладные ошибки с HTTP-статусами.

Зависимости внедряются вручную в `internal/services/services-container`.

## Быстрый старт

### Предварительные требования
- Go 1.26+
- Docker и Docker Compose (для базы данных)

### Подготовка окружения
```bash
cp .env.example .env
```

Сгенерируйте надёжный `JWT_SECRET` (не короче 32 символов) — без него приложение
не запустится. Например:
```bash
# Linux/macOS
openssl rand -base64 48
# PowerShell
[Convert]::ToBase64String((1..48 | ForEach-Object { Get-Random -Maximum 256 }))
```

### Вариант 1. Всё в Docker
```bash
docker compose up --build
```
Приложение: http://localhost:8080, PostgreSQL: `localhost:15432`.

### Вариант 2. База в Docker, приложение локально
```bash
docker compose up -d postgres
go run ./cmd
```

Локально приложению нужны переменные окружения. Их можно задать в `.env`
и экспортировать, либо указать вручную. Для локального запуска используются
`DB_HOST=localhost` и `DB_PORT=15432` (значения по умолчанию из `.env.example`).

PowerShell:
```powershell
$env:JWT_SECRET="<ваш-секрет-минимум-32-символа>"
$env:DB_HOST="localhost"; $env:DB_PORT="15432"
$env:DB_USER="postgres"; $env:DB_PASSWORD="postgres"; $env:DB_NAME="ratebooks"
go run ./cmd
```

При старте приложение автоматически применяет миграции.

### Администратор
Если заданы `ADMIN_EMAIL` и `ADMIN_PASSWORD`, при старте создаётся администратор
(идемпотентно). Пароль должен быть не короче 8 символов и содержать буквы и цифры.

## Переменные окружения

| Переменная | По умолчанию | Описание |
|---|---|---|
| `ENV` | `development` | Окружение (`development` включает dev-режим) |
| `LOG_LEVEL` | `INFO` | `DEBUG`, `INFO`, `WARN`, `ERROR` |
| `LOG_FILE` | `/app/logs/app.log` | Путь к файлу логов (пусто — только stdout) |
| `BACKEND_PORT` | `8080` | Порт HTTP-сервера |
| `FRONTEND_ORIGIN` | `http://localhost:5173` | Разрешённый origin для CORS |
| `JWT_SECRET` | — | **Обязателен**, минимум 32 символа |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | — | Необязательное сидирование администратора |
| `DB_HOST` | `postgres` | Хост PostgreSQL |
| `DB_PORT` | `5432` | Порт PostgreSQL |
| `DB_USER` | `postgres` | Пользователь БД |
| `DB_PASSWORD` | `postgres` | Пароль БД |
| `DB_NAME` | `ratebooks` | Имя БД |
| `COVER_WORKERS` | `3` | Число воркеров загрузки обложек |
| `COVER_DAILY_LIMIT` | `100` | Дневной лимит внешних запросов |
| `COVER_HTTP_TIMEOUT` | `10s` | Таймаут HTTP-запросов воркера |
| `GOOGLE_BOOKS_API_KEY` | — | Ключ Google Books API (необязательно) |
| `UPLOAD_DIR` | `/app/uploads/covers` | Каталог для файлов обложек |

Для compose дополнительно используются `POSTGRES_USER`, `POSTGRES_PASSWORD`,
`POSTGRES_DB`, `POSTGRES_PORT` (порт БД на хосте, по умолчанию `15432`).

## Запуск в Docker
- `Dockerfile` — многоступенчатая сборка: статический бинарник на `golang:1.26-alpine`,
  рантайм на `alpine:3.21`, запуск от непривилегированного пользователя.
- `docker-compose.yml` поднимает `postgres` (с healthcheck) и `app`, который стартует
  только после готовности БД.
- Данные БД, обложки и логи вынесены в именованные тома
  (`postgres_data`, `uploads`, `logs`).

## Godoc-документация
Каждый пакет снабжён doc-комментариями, поэтому документация доступна стандартными
средствами Go:

```bash
# Обзор пакета
go doc ./internal/services/books-service

# Вся документация по проекту
go doc -all ./...
```

Для локального веб-интерфейса:
```bash
go install golang.org/x/tools/cmd/godoc@latest
godoc -http=:6060
# открыть http://localhost:6060/pkg/rate_books/
```

## API
Спецификация OpenAPI (Swagger 2.0): `docs/swagger.yaml` (и `docs/swagger.json`).
Базовый префикс — `/api`, health-check — `/health`. Мутирующие запросы требуют
заголовок `X-CSRF-Token`, совпадающий с cookie `csrf_token`.

### Генерация OpenAPI
Спецификация собирается из godoc-аннотаций (`@Summary`, `@Router`, ...) у хендлеров.
Общая информация описана в `cmd/main.go`.

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/main.go -o docs --ot json,yaml \
  --parseInternal --parseDependency --parseDependencyLevel 1 \
  --exclude front,temp_files,docs
```

## Особенности реализации
### Аутентификация
- JWT хранится в HttpOnly cookie `access_token`.
- CSRF-токен — в cookie `csrf_token` и заголовке `X-CSRF-Token`.
- При выходе cookie очищаются.

### Ролевая модель
- Обычный пользователь видит только книги из своей библиотеки.
- Администратор управляет пользователями, книгами, авторами, жанрами и обложками.
- Проверка прав выполняется middleware `RequireAuth` / `RequireAdmin`.

### Логирование
- Уровни `DEBUG`, `INFO`, `WARN`, `ERROR`, формат `key=value`.
- Дублирование в файл (кроме `DEBUG`), если задан `LOG_FILE`.

### Graceful shutdown
По `SIGINT`/`SIGTERM` сервер перестаёт принимать соединения, останавливает
воркер обложек и закрывает пул подключений к БД.

### Миграции
- Применяются автоматически при старте (`goose`).
- Файлы: `internal/repos/db/migrations/`, встроены в бинарник.

### Транзакции
- `TxManager.WithTx` кладёт `pgx.Tx` в контекст; репозитории автоматически
  используют его, поэтому все операции в составе транзакции атомарны.
- Вложенный `WithTx` переиспользует уже открытую транзакцию.

### Безопасность
- bcrypt для паролей, JWT в HttpOnly cookie, CSRF для POST/PUT/DELETE.
- CORS только для `FRONTEND_ORIGIN`.
- Проверка пути при раздаче обложек (только UUID + `.jpg`).

## Структура проекта
```
cmd/main.go                  # точка входа, сборка зависимостей
internal/
  api/                       # роутер, статика, handlers, middlewares
  apperr/                    # прикладные ошибки
  config/                    # конфигурация из окружения
  models/                    # доменные модели
  repos/                     # репозитории (pgx) и менеджер транзакций
  services/                  # бизнес-логика по доменам
pkg/logger/                  # структурированный логгер
docs/swagger.yaml            # сгенерированная спецификация API
```