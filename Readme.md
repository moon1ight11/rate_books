# Rate Books

Full-stack сервис читательского дневника: SPA на React + REST API на Go.
Пользователи добавляют книги, ставят оценки, ведут личную библиотеку и
статистику чтения; администраторы управляют книгами, авторами, жанрами,
обложками и объединением дубликатов.

## Содержание
- [Возможности](#возможности)
- [Технологический стек](#технологический-стек)
- [Архитектура](#архитектура)
- [Быстрый старт](#быстрый-старт)
- [Переменные окружения](#переменные-окружения)
- [Запуск в Docker](#запуск-в-docker)
- [Деплой в production](#деплой-в-production)
- [Godoc-документация](#godoc-документация)
- [API](#api)
- [Особенности реализации](#особенности-реализации)
- [Структура проекта](#структура-проекта)

## Возможности
- **Аутентификация** — JWT в HttpOnly cookie + CSRF-защита мутирующих запросов.
- **Пользователи** — регистрация, вход, обновление профиля, смена пароля, удаление.
- **Общий каталог** — все авторизованные пользователи видят все книги каталога;
  личная библиотека («Мои книги») ведётся отдельно.
- **Книги** — CRUD, жанры, обложки, автоматическая загрузка вариантов обложек
  из Open Library и Google Books с возможностью выбрать подходящую.
- **Авторы** — CRUD, фото автора, слияние дубликатов.
- **Слияние книг** — перенос читателей, жанров и обложки с дубликата на основную книгу.
- **Личная библиотека** — статусы `want_to_read` / `read`, оценки 1–10, комментарии,
  фильтры и сортировки; повторное добавление обновляет существующую запись.
- **Неполные даты** — даты издания, рождения и прочтения можно указывать как
  `ГГГГ`, `ГГГГ-ММ` или `ГГГГ-ММ-ДД`; точность сохраняется и учитывается при выводе.
- **Статистика** — личная (по годам, жанрам, авторам) и административная.
- **Счётчик читателей** — реальное число пользователей, добавивших книгу.
- **Адаптивный интерфейс** — бумажная тема, мобильная шапка с меню, шторки фильтров,
  полноэкранные модалки на мобильных.
- **Ролевая модель** — пользователь (`is_admin = false`) и администратор.

## Технологический стек
### Backend
- **Go 1.26**
- **HTTP-роутер** — go-chi/chi
- **PostgreSQL 17.5**, драйвер jackc/pgx
- **Миграции** — pressly/goose (встроены в бинарник через `embed`)
- **JWT** — golang-jwt, **bcrypt** — хеширование паролей
- **Конфигурация** — переменные окружения (`.env` для Docker Compose)
- **Логирование** — собственный структурированный логгер (`pkg/logger`)
- **Изображения** — disintegration/imaging (обложки и фото авторов)

### Frontend (`front/`)
- **React 18 + Vite 6**
- **React Router 6** — маршрутизация и guard-компоненты
- **Tailwind CSS 4** — дизайн-система «старая бумага / дерево»,
  шрифты Cormorant + PT Serif
- **Сборка** — `npm run build` (статика в `front/dist`)

### Инфраструктура
- **Docker + Docker Compose** — dev- и prod-конфигурации
- **nginx** — раздача SPA и reverse-proxy к API в production

## Архитектура
Слоистое разделение (Clean Architecture):

- **Handler** (`internal/api/handlers`) — HTTP-слой, декодирование запросов и формирование ответов.
- **Middleware** (`internal/api/middlewares`) — auth, CSRF, CORS, request-id, логирование, recover.
- **Service** (`internal/services/*`) — бизнес-логика и координация транзакций.
- **Repository** (`internal/repos/*`) — доступ к PostgreSQL; репозитории работают через
  контекст транзакции, поэтому операции внутри `TxManager.WithTx` выполняются атомарно.
- **Domain** (`internal/models`) — модели предметной области.
- **Ошибки** (`internal/apperr`) — типизированные прикладные ошибки с HTTP-статусами.
- **Frontend** (`front/src`) — React SPA: `pages/` (экраны), `components/` (UI-кит),
  `lib/api.js` (HTTP-клиент, CSRF, cookies), `auth/AuthContext` (сессия).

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

### Вариант 3. Фронтенд локально
```bash
cd front
npm ci
npm run dev
```
Vite поднимается на http://localhost:5173 и проксирует `/api`, `/uploads`, `/static`
на `http://localhost:8080`; адрес бэкенда можно переопределить через `VITE_PROXY_TARGET`.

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
| `AUTHOR_PHOTO_DIR` | `/app/uploads/authors` | Каталог для фото авторов |
| `HTTP_PORT` | `80` | Публичный порт nginx в `docker-compose.prod.yml` |

Для compose дополнительно используются `POSTGRES_USER`, `POSTGRES_PASSWORD`,
`POSTGRES_DB`, `POSTGRES_PORT` (порт БД на хосте, по умолчанию `15432`).

## Запуск в Docker
- `df/Dockerfile` — многоступенчатая сборка: статический бинарник на `golang:1.26-alpine`,
  рантайм на `alpine:3.21`, запуск от непривилегированного пользователя.
- `docker-compose.yml` поднимает `postgres` (с healthcheck) и `app`, который стартует
  только после готовности БД (dev-режим, порт `8080`).
- `front/Dockerfile` — сборка SPA на `node:20-alpine` и раздача через `nginx:1.27-alpine`
  с проксированием API.
- Данные БД, загрузки (обложки и фото) и логи вынесены в именованные тома
  (`postgres_data`, `uploads`, `logs`).

## Деплой в production
Production-конфигурация — `docker-compose.prod.yml`: `postgres` + `backend` + `frontend`
(nginx раздаёт SPA и проксирует `/api`, `/uploads`, `/static` на бэкенд).

1. Подготовьте окружение и секреты:
   ```bash
   cp .env.example .env
   # ENV=production, JWT_SECRET >= 64 символов, ADMIN_PASSWORD, FRONTEND_ORIGIN,
   # HTTP_PORT (по умолчанию 80)
   ```
2. Соберите и запустите:
   ```bash
   docker compose -f docker-compose.prod.yml up -d --build
   ```
3. Проверьте:
   ```bash
   curl -f http://localhost/health
   ```
   Приложение — http://localhost, миграции применяются автоматически при старте бэкенда.
4. Обновление:
   ```bash
   git pull
   docker compose -f docker-compose.prod.yml up -d --build
   ```
5. TLS: поставьте nginx/балансировщик перед контейнером `frontend` (или смонтируйте
   сертификаты и добавьте `listen 443 ssl`), cookie рассчитаны на same-site через прокси.

Бэкапы: том `postgres_data` — через `pg_dump` по расписанию; том `uploads` — с обложками
и фото авторов.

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
- Каталог книг общий: все авторизованные пользователи видят все книги.
- «Мои книги» — личная библиотека пользователя (статусы, оценки, комментарии).
- Администратор управляет пользователями, книгами, авторами, жанрами, обложками
  и объединением дубликатов.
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

### Неполные даты
- Даты `books.release_date`, `authors.birth_date`, `user_books.read_date` хранятся
  в `DATE`, точность (`day` / `month` / `year`) — в колонках `*_precision`.
- API принимает `ГГГГ`, `ГГГГ-ММ`, `ГГГГ-ММ-ДД`; недостающие части заполняются
  первым числом месяца/январём, а на фронте выводятся как «1869 г.» или «05.1869».

### Обложки и фото авторов
- Воркер собирает до 4 вариантов обложки из Open Library и Google Books,
  сохраняет их в `covers` / `cover_candidates`; администратор выбирает вариант
  на странице книги.
- Загрузка обложек и фото авторов — JPEG/PNG с ресайзом; файлы хранятся в
  `UPLOAD_DIR` и `AUTHOR_PHOTO_DIR` и раздаются по `/uploads/...`.

### Объединение дубликатов
- Авторы: книги дубликата переносятся к основному автору, совпадающие книги объединяются.
- Книги: читатели (`user_books`), жанры и обложка переносятся к основной книге,
  конфликты уникальности разрешаются в пользу более поздней записи.

### Повторное добавление книги
- Если книга уже есть в библиотеке (включая мягко удалённую запись), `POST /api/my-books`
  обновляет существующую запись (статус, оценка, дата, комментарий) вместо ошибки.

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
front/                       # React SPA (Vite + Tailwind)
  src/                       # pages, components, lib, auth
  Dockerfile                 # сборка SPA + nginx
  nginx.conf                 # SPA и reverse-proxy к API
docs/swagger.yaml            # сгенерированная спецификация API
df/Dockerfile                # образ бэкенда
docker-compose.yml           # dev: postgres + backend
docker-compose.prod.yml      # prod: postgres + backend + nginx (фронт)
```