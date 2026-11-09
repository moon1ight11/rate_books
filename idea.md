## 1. Общее описание

rateBooks — веб-приложение «Личная библиотека». Пользователь ведёт учёт
прочитанных и желаемых книг, ставит оценки, пишет комментарии, смотрит
статистику. Книги, авторы и жанры хранятся в общем каталоге; у каждого
пользователя — своя подборка (user_books).

Приложение состоит из:

- REST API на Go + PostgreSQL
- SPA на React + TypeScript
- Асинхронного воркера автопоиска обложек
- Nginx как единой точки входа

### 1.1. Ключевые сценарии

- Регистрация и вход по email/паролю
- Добавление книги в личную библиотеку:
  - выбрать существующего автора → существующую книгу, или
  - создать нового автора → новую книгу
- Указать статус (want_to_read / read), оценку (1–10), дату прочтения,
  комментарий (Markdown)
- Фильтрация, сортировка, пагинация личной библиотеки
- Просмотр статистики (графики по годам, жанрам, авторам)
- Админ: управление справочниками, объединение дубликатов авторов,
  soft delete, общая статистика

### 1.2. Принципы

- Общий каталог + личная подборка. Книги, авторы и жанры — единые для всех.
  Пользователь работает со своей таблицей user_books. В каталоге видит только
  те книги, что уже добавил сам (админ видит всё).
- Soft delete для авторов и книг — защита user_books пользователей.
- Асинхронный воркер обложек — POST не блокируется поиском картинки.
- HttpOnly cookie + CSRF — токен недоступен JS.
- Единый контракт API — источник правды для бэка и фронта (этот документ).

---

## 2. Архитектура

### 2.1. Компоненты

Nginx слушает порт 80 и маршрутизирует:

- /            → frontend (SPA, статика из контейнера frontend)
- /api/*       → backend (порт 8080)
- /uploads/*   → backend (раздача обложек, публично, без auth)
- /swagger/*   → backend (только в dev-режиме)

Backend (Go) содержит:

- HTTP API (chi-роутер)
- Services (бизнес-логика)
- Repositories (доступ к БД)
- Cover worker (пул горутин, асинхронный поиск обложек)

PostgreSQL 15 — единственная БД, том pgdata.

### 2.2. Структура репозитория

rateBooks/
├── backend/
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── config/          # загрузка ENV
│   │   ├── logger/          # кастомный логгер
│   │   ├── db/              # подключение, миграции
│   │   ├── models/          # доменные структуры
│   │   ├── repositories/    # слой доступа к БД
│   │   ├── services/        # бизнес-логика
│   │   ├── handlers/        # HTTP-хендлеры
│   │   ├── middleware/      # auth, csrf, cors, logging, ratelimit
│   │   ├── coverworker/     # воркер обложек
│   │   ├── validator/       # валидация входных данных
│   │   └── apperr/          # типы ошибок
│   ├── migrations/          # goose SQL-миграции
│   ├── docs/                # swagger (генерится)
│   ├── uploads/covers/      # обложки (volume)
│   ├── static/placeholder.jpg
│   ├── go.mod, go.sum, Dockerfile
├── frontend/
│   ├── src/
│   │   ├── api/             # axios-клиент, эндпоинты
│   │   ├── types/           # TS-типы API (вручную)
│   │   ├── store/           # Redux Toolkit + RTK Query
│   │   ├── router/          # маршруты, guards
│   │   ├── pages/           # страницы
│   │   ├── components/      # переиспользуемые компоненты
│   │   ├── hooks/           # кастомные хуки
│   │   ├── utils/           # утилиты
│   │   ├── styles/          # глобальные стили, переменные
│   │   ├── App.tsx, main.tsx
│   ├── public/
│   ├── index.html, vite.config.ts, tsconfig.json, Dockerfile
├── nginx/nginx.conf
├── docker-compose.yml
├── .env.example
├── .github/workflows/ci.yml
├── TZ.md
├── ROADMAP.md
└── README.md

### 2.3. Потоки данных

Регистрация/вход:

1. Frontend → POST /api/auth/register (JSON, withCredentials)
2. Backend валидирует, хэширует пароль, создаёт user, генерит JWT
3. Backend ставит две cookie: access_token (HttpOnly, SameSite=Lax) и
   csrf_token (не HttpOnly, читается JS)
4. Frontend сохраняет csrf_token в памяти (Redux), редиректит на /

Любой мутирующий запрос (POST/PUT/DELETE):

1. Axios-интерцептор добавляет заголовок X-CSRF-Token из Redux
2. Backend middleware сравнивает с cookie csrf_token
3. Если не совпало → 403 FORBIDDEN

Добавление книги:

1. Frontend → POST /api/my-books
2. Backend в транзакции: при необходимости создаёт автора/книгу/связи жанров,
   создаёт user_books, возвращает 201 с cover_path = null
3. Backend кладёт задачу в канал cover-worker'а
4. Worker: ищет обложку в OpenLibrary → Google Books, скачивает, ресайзит до
   300×400 JPEG, сохраняет /uploads/covers/{uuid}.jpg, обновляет covers
5. Frontend через 3 сек делает GET /api/my-books/{id} и обновляет карточку
   (или показывает плейсхолдер до ручного обновления)

Обложки (раздача):

- Nginx проксирует /uploads/* на backend, который раздаёт файлы без auth
- Имена файлов — UUID v4, перебор нерелевантен
- Плейсхолдер: /static/placeholder.jpg (embed в бинарь)

---

## 3. Технологический стек

### 3.1. Backend

- Язык: Go 1.22+
- HTTP-роутер: chi (github.com/go-chi/chi/v5)
- БД: PostgreSQL 15
- Драйвер БД: pgx/v5 (jackc/pgx)
- Миграции: goose (pressly/goose)
- JWT: golang-jwt/jwt/v5
- Хэширование: bcrypt (golang.org/x/crypto)
- UUID: github.com/google/uuid (v4)
- Swagger: swaggo/swag
- Валидация: go-playground/validator/v10
- Логирование: кастомный логгер (см. раздел 7)
- Rate limit: golang.org/x/time/rate
- Image resize: disintegration/imaging
- Тесты: testify, testcontainers-go
- Линтер: golangci-lint

### 3.2. Frontend

- React 18
- Сборка: Vite 5
- Язык: TypeScript 5
- Роутинг: React Router v6
- Стейт: Redux Toolkit + RTK Query
- HTTP: Axios (withCredentials)
- Стили: CSS Modules + CSS-переменные
- Формы: React Hook Form
- Валидация: Yup
- Диаграммы: Recharts
- Markdown: react-markdown + remark-gfm + rehype-sanitize
- Иконки: lucide-react
- Шрифты: Google Fonts (Cormorant, PT Serif)

### 3.3. Инфраструктура

- Docker + Docker Compose
- Nginx (reverse proxy + static)
- GitHub Actions (CI: lint + test backend)

---

## 4. Модель данных (PostgreSQL)

### 4.1. Общие правила

- Все ID — тип UUID (v4), генерируются в приложении (uuid.NewString()),
  колонка объявляется как UUID PRIMARY KEY
- Все таблицы имеют created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
- Таблицы с редактированием имеют updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
  и триггер на обновление (см. 4.2)
- Soft delete — колонка deleted_at TIMESTAMPTZ NULL (NULL = активна)
- Все внешние ключи — ON DELETE RESTRICT, кроме явно указанных случаев;
  каскады обрабатываются в коде через soft delete
- Enum-значения — через CHECK constraint, без отдельных типов ENUM
  (проще мигрировать)

### 4.2. Триггер updated_at

Создаётся функция set_updated_at() на plpgsql, которая при UPDATE
присваивает NEW.updated_at = NOW() и возвращает NEW. К каждой таблице
с updated_at привязывается триггер BEFORE UPDATE FOR EACH ROW.

### 4.3. Таблица users

Колонки:

- id — UUID, PRIMARY KEY
- username — VARCHAR(50), NOT NULL, UNIQUE
- email — VARCHAR(255), NOT NULL, UNIQUE
- password_hash — VARCHAR(255), NOT NULL
- birth_date — DATE, NULL
- is_admin — BOOLEAN, NOT NULL, DEFAULT FALSE
- created_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()
- updated_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()

Триггер: users_updated_at BEFORE UPDATE.
Индексы: по email, по username (оба уникальные — уже есть из UNIQUE,
дополнительные не нужны).

### 4.4. Таблица genres

Колонки:

- id — UUID, PRIMARY KEY
- name — VARCHAR(100), NOT NULL, UNIQUE
- created_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()
- updated_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()

Триггер: genres_updated_at BEFORE UPDATE.

Поле slug убрано (по решению — не используется).

### 4.5. Таблица authors

Колонки:

- id — UUID, PRIMARY KEY
- first_name — VARCHAR(100), NOT NULL
- last_name — VARCHAR(100), NOT NULL
- middle_name — VARCHAR(100), NULL
- birth_date — DATE, NULL
- country — VARCHAR(100), NULL
- bio — TEXT, NULL
- created_by — UUID, NULL, FK → users(id) ON DELETE SET NULL
- deleted_at — TIMESTAMPTZ, NULL
- created_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()
- updated_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()

Триггер: authors_updated_at BEFORE UPDATE.
Индексы:

- idx_authors_last_name по last_name
- idx_authors_deleted_at частичный по deleted_at WHERE deleted_at IS NULL
- idx_authors_search — GIN-индекс по to_tsvector('simple', конкатенация
  first_name, last_name, middle_name), для поиска по имени

### 4.6. Таблица books

Колонки:

- id — UUID, PRIMARY KEY
- title — VARCHAR(255), NOT NULL
- author_id — UUID, NOT NULL, FK → authors(id) ON DELETE RESTRICT
- release_date — DATE, NULL
- created_by — UUID, NULL, FK → users(id) ON DELETE SET NULL
- deleted_at — TIMESTAMPTZ, NULL
- created_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()
- updated_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()

Триггер: books_updated_at BEFORE UPDATE.
Индексы: по author_id, по title, частичный по deleted_at.

UNIQUE (title, author_id) убран — переиздания и переводы могут дублироваться.

### 4.7. Таблица book_genres (M2M)

Колонки:

- book_id — UUID, NOT NULL, FK → books(id) ON DELETE CASCADE
- genre_id — UUID, NOT NULL, FK → genres(id) ON DELETE CASCADE

PRIMARY KEY (book_id, genre_id).
Дополнительный индекс: idx_book_genres_genre_id по genre_id.

Здесь ON DELETE CASCADE — осознанное исключение: связка без сущности
не имеет смысла.

### 4.8. Таблица covers

Колонки:

- book_id — UUID, PRIMARY KEY, FK → books(id) ON DELETE CASCADE
- file_path — VARCHAR(255), NOT NULL
- source — VARCHAR(20), NOT NULL, CHECK (source IN ('manual','auto','placeholder'))
- created_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()
- updated_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()

Триггер: covers_updated_at BEFORE UPDATE.
Отдельного id нет — book_id и есть первичный ключ, связь 1:1.
source расширен значением 'placeholder' (явно фиксируем, что обложки нет).

### 4.9. Таблица user_books

Колонки:

- id — UUID, PRIMARY KEY
- user_id — UUID, NOT NULL, FK → users(id) ON DELETE CASCADE
- book_id — UUID, NOT NULL, FK → books(id) ON DELETE CASCADE
- status — VARCHAR(20), NOT NULL, DEFAULT 'want_to_read',
  CHECK (status IN ('want_to_read','read'))
- rating — INTEGER, NULL, CHECK (rating >= 1 AND rating <= 10)
- read_date — DATE, NULL
- comment — TEXT, NULL
- deleted_at — TIMESTAMPTZ, NULL
- created_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()
- updated_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW()

UNIQUE (user_id, book_id).
Триггер: user_books_updated_at BEFORE UPDATE.
Индексы: по user_id, book_id, status, rating, read_date.

Здесь ON DELETE CASCADE — осознанно: удаление пользователя или книги
сносит записи. Но в бизнес-логике мы стараемся этого не допускать
(soft delete у books и authors), поэтому каскад срабатывает только при
hard delete пользователя админом.

Правила согласованности (проверяются в сервисном слое, не в БД):

- Если status = 'want_to_read' → rating, read_date, comment должны быть NULL
- Если status = 'read' → read_date и rating обязательны

### 4.10. Диаграмма связей (текстом)

users 1 — ∞ user_books ∞ — 1 books
users 1 — ∞ authors (через created_by)
users 1 — ∞ books   (через created_by)
authors 1 — ∞ books
books ∞ — ∞ genres  (через book_genres)
books 1 — 1 covers

### 4.11. Миграции (goose)

Файлы в backend/migrations/:

- 00001_init_schema.sql — все таблицы, индексы, триггеры, функция set_updated_at
- 00002_seed_genres.sql — предзаполненные жанры (около 20 штук: Фантастика,
  Детектив, Роман, Фэнтези, Научпоп, История, Биография, Поэзия, Драма,
  Триллер, Ужасы, Приключения, Классика, Современная проза, Антиутопия,
  Психология, Философия, Религия, Бизнес, Саморазвитие)
- 00003_seed_admin.sql — создание админа из ENV (ADMIN_EMAIL, ADMIN_PASSWORD),
  если пользователя с таким email ещё нет

Каждая миграция — с секцией Goose Up и Goose Down.

## 5. API-контракт

### 5.0. Общие правила

Базовый префикс: /api

Формат данных: JSON, Content-Type: application/json; charset=utf-8

Аутентификация: HttpOnly cookie access_token (JWT, HS256, TTL 24ч).
CSRF: cookie csrf_token (не HttpOnly) + заголовок X-CSRF-Token для всех
мутирующих методов (POST/PUT/DELETE/PATCH).

Коды ответов:

- 200 — успех (GET, PUT)
- 201 — создано (POST)
- 204 — успех без тела (DELETE)
- 400 — ошибка валидации
- 401 — не авторизован (нет/просрочен токен)
- 403 — нет прав (или CSRF не совпал)
- 404 — ресурс не найден
- 409 — конфликт (email занят, дубликат и т.п.)
- 429 — превышен rate limit
- 500 — внутренняя ошибка

Единый формат ошибки (всегда):
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Поле email некорректно",
    "details": { "email": "must be a valid email" }
  }
}

Коды ошибок:

- VALIDATION_ERROR
- UNAUTHORIZED
- FORBIDDEN
- NOT_FOUND
- CONFLICT
- RATE_LIMITED
- INTERNAL_ERROR

Пагинация (для всех списочных эндпоинтов):

- Параметры: page (default 1, min 1), limit (default 10, min 1, max 100)
- Ответ содержит: items[], total, page, limit

Даты: формат YYYY-MM-DD для дат, RFC3339 (ISO 8601) для timestamp.
Все timestamp — UTC.

ID: UUID v4 в виде строки.

---

## 5.1. Аутентификация

### POST /api/auth/register — Регистрация (публичный)

Тело запроса:

- username: string, 3–50 символов, буквы/цифры/подчёркивание
- email: string, валидный email, до 255 символов
- password: string, минимум 8 символов, хотя бы одна буква и одна цифра
- confirm_password: string, должен совпадать с password

Успех 201:
{
  "user": {
    "id": "uuid",
    "username": "string",
    "email": "string",
    "is_admin": false
  }
}

Cookie в ответе:

- access_token=`<jwt>`; HttpOnly; SameSite=Lax; Path=/; Max-Age=86400
  (Secure=true в production)
- csrf_token=`<random>`; SameSite=Lax; Path=/; Max-Age=86400
  (Secure=true в production, НЕ HttpOnly)

Ошибки:

- 400 VALIDATION_ERROR — невалидные поля
- 409 CONFLICT — email или username уже заняты

### POST /api/auth/login — Вход (публичный)

Тело запроса:

- email: string
- password: string

Успех 200: тот же формат, что register.

Cookie: те же две.

Ошибки:

- 400 VALIDATION_ERROR
- 401 UNAUTHORIZED — неверный email или пароль (единое сообщение,
  чтобы не палить существование email)
- 429 RATE_LIMITED — больше 5 попыток в минуту с одного IP

### POST /api/auth/logout — Выход (авторизованный)

Тело: пустое.

Успех 204. Backend ставит access_token и csrf_token с Max-Age=0.

### PUT /api/auth/password — Смена пароля (авторизованный)

Тело:

- old_password: string
- new_password: string, те же требования, что при регистрации
- confirm_password: string

Успех 200:
{ "message": "Пароль успешно изменён" }

Ошибки:

- 400 VALIDATION_ERROR
- 401 UNAUTHORIZED — старый пароль неверен

---

## 5.2. Пользователи

### GET /api/users/me — Текущий пользователь (авторизованный)

Успех 200:
{
  "id": "uuid",
  "username": "string",
  "email": "string",
  "birth_date": "1990-01-01" | null,
  "is_admin": false,
  "created_at": "2024-01-01T00:00:00Z"
}

### PUT /api/users/me — Обновление профиля (авторизованный)

Тело (все поля опциональны, но хотя бы одно):

- username: string
- email: string
- birth_date: "YYYY-MM-DD" | null

Успех 200: обновлённый объект user (как в GET).

Ошибки:

- 400 VALIDATION_ERROR
- 409 CONFLICT — новый email/username занят

### DELETE /api/users/me — Удаление аккаунта (авторизованный)

Тело:

- password: string — подтверждение

Успех 204. Hard delete: пользователь и все его user_books удаляются
каскадом. Cookie сбрасываются.

Ошибки:

- 401 UNAUTHORIZED — неверный пароль

### GET /api/users — Список пользователей (админ)

Параметры:

- page, limit
- search — по username или email (ILIKE '%search%')

Успех 200:
{
  "items": [
    {
      "id": "uuid",
      "username": "string",
      "email": "string",
      "is_admin": false,
      "books_count": 12,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 100, "page": 1, "limit": 10
}

### DELETE /api/users/ — Удаление пользователя (админ)

Успех 204. Hard delete (каскадом сносит его user_books).
Нельзя удалить самого себя — 400 VALIDATION_ERROR.

---

## 5.3. Личная библиотека

### GET /api/my-books — Список книг пользователя (авторизованный)

Параметры:

- page (default 1)
- limit (default 10, max 100)
- sort (default rating_desc)
  Варианты: rating_desc, rating_asc, read_date_desc, read_date_asc,
  title_asc, title_desc, author_asc, author_desc, created_at_desc
- status — read | want_to_read (если не указан — все)
- genre_ids — строка "uuid1,uuid2,uuid3"
- author_id — UUID
- read_date_from, read_date_to — YYYY-MM-DD
- release_date_from, release_date_to — YYYY-MM-DD
- rating_from, rating_to — 1..10
- search — поиск по title (ILIKE '%search%')

Успех 200:
{
  "items": [
    {
      "id": "uuid",              // id user_books
      "book": {
        "id": "uuid",
        "title": "string",
        "author": {
          "id": "uuid",
          "first_name": "string",
          "last_name": "string",
          "middle_name": "string" | null
        },
        "genres": [
          { "id": "uuid", "name": "string" }
        ],
        "release_date": "2020-01-01" | null,
        "cover_path": "/uploads/covers/uuid.jpg" | null
      },
      "status": "read",
      "rating": 8 | null,
      "read_date": "2024-01-01" | null,
      "comment": "string" | null,
      "created_at": "...",
      "updated_at": "..."
    }
  ],
  "total": 100, "page": 1, "limit": 10
}

Правила:

- Пользователь видит только свои user_books (WHERE user_id = current_user
  AND deleted_at IS NULL)
- Если у книги нет обложки — cover_path = null, фронт подставляет плейсхолдер

### POST /api/my-books — Добавление книги (авторизованный)

Три варианта тела (взаимоисключающие, ровно один из трёх):

Вариант A — книга уже существует:
{
  "book_id": "uuid",
  "status": "read" | "want_to_read",
  "rating": 8 | null,
  "read_date": "2024-01-01" | null,
  "comment": "string" | null
}

Вариант B — новая книга, существующий автор:
{
  "new_book": {
    "title": "string",
    "author_id": "uuid",
    "release_date": "2020-01-01" | null,
    "genre_ids": ["uuid", "uuid"]
  },
  "status": "...", "rating": ..., "read_date": ..., "comment": ...
}

Вариант C — новый автор и новая книга:
{
  "new_book": {
    "title": "string",
    "new_author": {
      "first_name": "string",
      "last_name": "string",
      "middle_name": "string" | null,
      "birth_date": "1990-01-01" | null,
      "country": "string" | null,
      "bio": "string" | null
    },
    "release_date": "2020-01-01" | null,
    "genre_ids": ["uuid"]
  },
  "status": "...", "rating": ..., "read_date": ..., "comment": ...
}

Успех 201: объект user_book (как элемент items[] в GET).
cover_path = null в ответе, обложка появится позже через воркер.

Правила согласованности (валидируются в сервисе):

- status = 'want_to_read' → rating, read_date, comment игнорируются,
  принудительно NULL
- status = 'read' → read_date и rating обязательны

Ошибки:

- 400 VALIDATION_ERROR
- 404 NOT_FOUND — book_id/author_id не существует
- 409 CONFLICT — книга уже в библиотеке пользователя (UNIQUE user_id+book_id)

### GET /api/my-books/ — Информация о записи (авторизованный)

id — это id user_books.

Успех 200: тот же объект, что в items[].

Ошибки:

- 404 NOT_FOUND — нет записи или она принадлежит другому пользователю

### PUT /api/my-books/ — Обновление записи (авторизованный)

Тело:
{
  "status": "read",
  "rating": 9 | null,
  "read_date": "2024-02-01" | null,
  "comment": "string" | null
}

Все поля опциональны, но хотя бы одно.

Успех 200: обновлённый объект.

Правила согласованности — те же.

Ошибки:

- 400 VALIDATION_ERROR
- 404 NOT_FOUND

### DELETE /api/my-books/ — Удаление из библиотеки (авторизованный)

Успех 204. Soft delete: user_books.deleted_at = NOW().
Книга и автор остаются в каталоге, если их кто-то ещё использует.

### GET /api/my-books/stats — Статистика (авторизованный)

Важно: роут объявляется ВЫШЕ /api/my-books/{id} в chi, чтобы "stats"
не распарсилось как UUID.

Успех 200:
{
  "total_read": 50,
  "total_want_to_read": 8,
  "avg_rating": 7.5,
  "books_by_year": [
    { "year": 2023, "count": 20, "avg_rating": 7.8 }
  ],
  "books_by_genre": [
    { "genre": "string", "count": 15 }
  ],
  "top_authors_by_count": [
    { "author": "string", "count": 10 }
  ],
  "top_authors_by_rating": [
    { "author": "string", "avg_rating": 8.5, "count": 5 }
  ],
  "books_by_release_year": [
    { "year": 2015, "count": 7 }
  ],
  "oldest_book": { "title": "string", "author": "string",
                   "release_date": "1900-01-01" } | null,
  "newest_book": { "title": "string", "author": "string",
                   "release_date": "2024-01-01" } | null
}

Правила:

- Все агрегаты — только по user_books текущего пользователя,
  WHERE deleted_at IS NULL
- top_authors_by_count и top_authors_by_rating — TOP-10
- avg_rating — округление до 1 знака после запятой
- books_by_year — группировка по EXTRACT(YEAR FROM read_date)
  для записей со status = 'read'
- books_by_release_year — по EXTRACT(YEAR FROM books.release_date)

---

## 5.4. Общий справочник

### 5.4.1. Авторы

GET /api/authors — Список авторов (авторизованный)
Параметры: page, limit, search (по first_name/last_name/middle_name).
Возвращает только active (deleted_at IS NULL), с полем books_count.

POST /api/authors — Создание автора (авторизованный)
Тело: first_name, last_name, middle_name, birth_date, country, bio
created_by = current_user_id.
Успех 201 — объект автора.

GET /api/authors/{id} — Информация об авторе (авторизованный)
Успех 200 — объект автора с полем books_count.

PUT /api/authors/{id} — Обновление (админ)
Тело — как в POST, все поля опциональны.

DELETE /api/authors/{id} — Удаление (админ)
Soft delete: authors.deleted_at = NOW().
Каскадно (в коде, в одной транзакции) soft delete всех его книг
(books.deleted_at = NOW()) и всех user_books этих книг
(user_books.deleted_at = NOW()).

POST /api/authors/merge — Объединение дубликатов (админ)
Тело: primary_author_id, duplicate_author_id

Логика объединения (в одной транзакции):

1. Проверить, что оба автора существуют и не deleted.
2. Все книги дубликата перевести на primary_author_id
   (books.author_id = primary_author_id).
3. Для книг, у которых title совпадает с уже существующей книгой
   основного автора — объединить:
   - user_books дубликата переносятся на основную книгу
   - При конфликте UNIQUE (user_id, book_id): оставляем запись
     с более поздним updated_at, старую помечаем deleted_at = NOW()
   - book_genres дубликата переносятся (ON CONFLICT DO NOTHING)
   - Обложка дубликата: если у основной нет — переносим (UPDATE covers
     SET book_id = основной); если есть у обеих — удаляем файл дубликата
   - Книга-дубликат помечается deleted_at = NOW()
4. Автор-дубликат помечается deleted_at = NOW().

Ответ 200:
{ "message": "Авторы объединены",
  "primary_author_id": "uuid",
  "books_moved": 5,
  "books_merged": 2 }

Ошибки:

- 400 VALIDATION_ERROR — одинаковые id или невалидные
- 404 NOT_FOUND

GET /api/authors/{id}/books — Книги автора (авторизованный)
Параметры: page, limit.
Возвращает активные книги автора.

### 5.4.2. Книги

GET /api/books — Список книг (авторизованный)
Параметры: page, limit, search (по title), author_id, genre_id.
По умолчанию возвращает только те книги, которые пользователь уже
добавил в свою библиотеку (JOIN user_books ON user_id = current_user
AND deleted_at IS NULL). Админ видит все активные книги.
Флаг ?scope=all (только для админа) — все активные книги каталога.

POST /api/books — Создание книги (авторизованный)
Тело: title, author_id, release_date, genre_ids[].
created_by = current_user_id.
Успех 201.

GET /api/books/{id} — Информация о книге (авторизованный)
Успех 200. Если книга не в библиотеке пользователя и он не админ — 404.

PUT /api/books/{id} — Обновление (админ)
Тело: title, author_id, release_date, genre_ids[] (опционально каждое).

DELETE /api/books/{id} — Удаление (админ)
Soft delete: books.deleted_at = NOW().
Каскадно (в коде): user_books этой книги тоже soft delete.

### 5.4.3. Жанры

GET /api/genres — Список жанров (авторизованный)
Без пагинации (их мало), возвращает все с полем books_count.
Успех 200: { "items": [ { "id": "uuid", "name": "string",
                          "books_count": 15 } ] }

POST /api/genres — Создание жанра (авторизованный)
Тело: name. Успех 201.
409 CONFLICT, если name занято.

PUT /api/genres/{id} — Обновление (админ)
DELETE /api/genres/{id} — Удаление (админ)
Hard delete. Связи book_genres удаляются каскадом (ON DELETE CASCADE).
Если у жанра есть книги — всё равно разрешаем, связи пропадут.

### 5.4.4. Обложки

GET /api/covers/{book_id} — Получение обложки (авторизованный)
Возвращает JSON: { "book_id": "uuid", "file_path": "...", "source": "..." }
Сам файл раздаётся по /uploads/covers/{filename} без auth.
Если обложки нет — 404 NOT_FOUND.

POST /api/covers/{book_id} — Загрузка вручную (админ)
multipart/form-data, поле file (JPEG/PNG, до 5 МБ).
Backend: ресайз до 300×400 (сохраняя пропорции с обрезкой по центру),
конвертация в JPEG, сохранение под UUID-именем.
Обновляет/создаёт запись в covers с source = 'manual'.
Если у книги уже была обложка — старый файл удаляется с диска.
Успех 200: объект covers.

DELETE /api/covers/{book_id} — Удаление обложки (админ)
Удаляет запись covers и файл с диска.
Успех 204.

### 5.4.5. Администрирование

GET /api/admin/stats — Общая статистика (админ)
Успех 200:
{
  "total_users": 10,
  "total_books": 500,
  "total_authors": 200,
  "total_genres": 30,
  "total_user_books": 1200
}

---

## 5.5. Раздача файлов

GET /uploads/covers/{filename} — публичный, без auth.
Отдаётся бэкендом через http.ServeFile с проверкой имени
(только [a-f0-9-]+\.jpg), чтобы не было path traversal.
Cache-Control: public, max-age=86400.

GET /static/placeholder.jpg — публичный плейсхолдер, embed в бинарь
через go:embed.

---

## 5.6. Служебные эндпоинты

GET /health — публичный, без auth.
Ответ 200: { "status": "ok", "db": "ok" | "fail" }
Проверяет ping к БД. Используется Docker healthcheck.

GET /swagger/* — Swagger UI (только в dev-режиме, ENV=development).

## 6. Аутентификация и безопасность

### 6.1. JWT и cookie

Алгоритм: HS256. Секрет — ENV JWT_SECRET (минимум 32 символа).
Payload:

- sub — user_id (UUID)
- is_admin — bool
- iat — issued at (Unix)
- exp — expiration (iat + 24ч)

Транспорт: HttpOnly cookie access_token.
Атрибуты:

- HttpOnly
- SameSite=Lax
- Path=/
- Max-Age=86400 (24ч)
- Secure=true только в production (ENV=production)

Отдельная cookie csrf_token:

- НЕ HttpOnly (читается JS)
- SameSite=Lax, Path=/, Max-Age=86400, Secure как выше
- Значение — 32 случайных байта в hex (crypto/rand)

### 6.2. CSRF-защита

Double-submit cookie:

1. Backend при логине/регистрации ставит cookie csrf_token
2. Frontend при загрузке приложения читает csrf_token из document.cookie
   и кладёт в Redux
3. Axios-интерцептор добавляет заголовок X-CSRF-Token ко всем
   POST/PUT/DELETE/PATCH
4. Backend middleware на мутирующих методах сравнивает значение из
   заголовка с cookie. Не совпало или пусто — 403 FORBIDDEN.

Освобождены от CSRF-проверки:

- POST /api/auth/register
- POST /api/auth/login
  (эти ручки сами выставляют cookie)

### 6.3. Middleware-цепочка (порядок важен)

1. RequestID — генерит UUID на запрос, кладёт в контекст и заголовок
   X-Request-ID
2. RealIP — определяет реальный IP (учитывает X-Forwarded-For от Nginx)
3. Logger — логирует запрос после завершения
4. Recoverer — перехватывает паники, отвечает 500 INTERNAL_ERROR
5. CORS — только для origin из ENV FRONTEND_ORIGIN, с
   Access-Control-Allow-Credentials: true
6. RateLimit — для /api/auth/login (5/мин на IP)
7. Auth — читает cookie access_token, валидирует JWT, кладёт user в контекст
8. CSRF — проверяет заголовок на мутирующих методах
9. RequireAuth — 401, если user не в контексте
10. RequireAdmin — 403, если !is_admin

### 6.4. Rate limiting

Реализация: golang.org/x/time/rate, in-memory map[ip]*rate.Limiter
с периодической очисткой (раз в час удаляем неактивные > 1ч).

Лимиты:

- POST /api/auth/login — 5 запросов/мин на IP
- POST /api/auth/register — 3 запроса/мин на IP
- Остальные — 100 запросов/мин на IP (защита от перебора)

При превышении — 429 RATE_LIMITED с Retry-After.

### 6.5. Валидация входных данных

Библиотека: go-playground/validator/v10.
Теги на структурах запросов: required, email, min, max, uuid, oneof, gte, lte.
Проверка на уровне хендлера → 400 VALIDATION_ERROR с details по полям.

Дополнительно в сервисах:

- username — только [a-zA-Z0-9_], 3–50
- password — минимум 8 символов, минимум 1 буква + 1 цифра
- title книги — не пустой, до 255
- comment — до 10000 символов

### 6.6. SQL-инъекции

Только параметризованные запросы через pgx.
Никаких fmt.Sprintf для SQL.
Динамические фильтры (например, genre_ids) — через плейсхолдеры $1, $2, ...
собранные в слайс args.

### 6.7. XSS

- Комментарии хранятся как есть (Markdown-исходник)
- Рендер на фронте: react-markdown + rehype-sanitize (whitelist тегов)
- Никакого dangerouslySetInnerHTML без санитайза
- Content-Security-Policy на Nginx: default-src 'self'; img-src 'self' data:;
  style-src 'self' 'unsafe-inline' https://fonts.googleapis.com;
  font-src 'self' https://fonts.gstatic.com; script-src 'self'

### 6.8. Пароли

bcrypt, cost 12.
При смене пароля — проверка старого.
При удалении аккаунта — подтверждение паролем.

### 6.9. CORS

Разрешён только FRONTEND_ORIGIN (например, http://localhost:5173 в dev,
https://ratebooks.example в prod).
Методы: GET, POST, PUT, DELETE, OPTIONS.
Заголовки: Content-Type, X-CSRF-Token, X-Request-ID.
Allow-Credentials: true.
В production фронт и бэк на одном origin через Nginx, CORS не срабатывает,
но middleware остаётся для dev.

---

## 7. Логирование

### 7.1. Формат

Кастомный логгер (без внешних зависимостей типа zap/logrus, только
стандартный log + своя обёртка).

Формат строки:
[2024-01-01T12:00:00Z] [LEVEL] [component] message key=value key=value

Уровни: DEBUG, INFO, WARN, ERROR.
Уровень задаётся через ENV LOG_LEVEL (default INFO).

Вывод:

- INFO/WARN/ERROR → stdout И файл /app/logs/app.log
- DEBUG → только stdout

Файл ротируется по размеру: при достижении 100 МБ переименовывается
в app.log.1 (старый .1 удаляется). Простая своя реализация, без
 lumberjack.

### 7.2. Что логируем

HTTP-запросы (middleware, после ответа):

- request_id, method, path, status, duration_ms, user_id (если есть), ip
  Уровень: INFO для 2xx/3xx, WARN для 4xx, ERROR для 5xx.

Аутентификация:

- INFO: успешный вход (user_id), регистрация (user_id)
- WARN: неудачный вход (email без user_id), невалидный CSRF
- INFO: выход, смена пароля

Действия пользователя:

- INFO: добавление книги (user_id, book_id, user_book_id)
- INFO: обновление user_books
- INFO: удаление из библиотеки

Админ-действия:

- INFO: merge авторов (primary, duplicate, счётчики)
- INFO: soft/hard delete автора, книги, пользователя
- INFO: загрузка обложки вручную

Воркер обложек:

- INFO: старт задачи (book_id, title, author)
- INFO: найдена обложка (source, url, duration_ms)
- WARN: обложка не найдена (book_id) — будет плейсхолдер
- WARN: rate limit исчерпан (осталось 0)
- ERROR: ошибка скачивания/ресайза (book_id, err)

Ошибки:

- ERROR: все 500-е с полным стектрейсом (debug.Stack())
- ERROR: ошибки БД (запрос, err) — но без параметров запроса, если
  там могут быть чувствительные данные

### 7.3. Чего НЕ логируем

- Пароли (ни в каком виде)
- JWT-токены целиком (только user_id)
- Содержимое cookie
- Полные тела запросов (только ключевые поля явно)
- Параметры SQL-запросов с PII

### 7.4. Интерфейс логгера

Пакет internal/logger предоставляет:

- logger.Debug(msg string, kv ...any)
- logger.Info(msg string, kv ...any)
- logger.Warn(msg string, kv ...any)
- logger.Error(msg string, kv ...any)
- logger.With(kv ...any) Logger — возвращает дочерний логгер
  с предустановленными полями (например, request_id, component)

Пример: logger.With("component", "auth").Info("user logged in",
"user_id", id)

---

## 8. Обработка ошибок

### 8.1. Типы ошибок (пакет internal/apperr)

Структура AppError:

- Code string — один из кодов (VALIDATION_ERROR, NOT_FOUND, ...)
- Message string — человекочитаемое сообщение
- Details map[string]any — опционально, детали по полям
- HTTPStatus int — соответствующий HTTP-код

Конструкторы:

- apperr.Validation(msg, details)
- apperr.Unauthorized(msg)
- apperr.Forbidden(msg)
- apperr.NotFound(msg)
- apperr.Conflict(msg)
- apperr.Internal(err)

### 8.2. Обработка в хендлерах

Хендлеры возвращают error. Централизованный middleware или
обёртка (respondError(w, err)):

- Если err — *AppError → сериализуем как есть
- Если err — обычная ошибка → логируем ERROR со стеком,
  отвечаем 500 INTERNAL_ERROR с обобщённым сообщением
  (без внутренних деталей)

### 8.3. Формат ответа

Всегда:
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Поле email некорректно",
    "details": { "email": "must be a valid email" }
  }
}

details опционально.

### 8.4. Ошибки БД

- pgx.ErrNoRows → NOT_FOUND
- Нарушение UNIQUE (код 23505) → CONFLICT с уточнением
  (email уже занят / username уже занят / книга уже в библиотеке)
- Нарушение FK (23503) → CONFLICT или VALIDATION_ERROR
- CHECK violation (23514) → VALIDATION_ERROR
- Остальное → INTERNAL_ERROR

Разбор кода ошибки через pgconn.PgError.

---

## 9. Воркер обложек

### 9.1. Архитектура

Пакет internal/coverworker.

При старте приложения создаётся worker pool:

- Количество воркеров: 3 (ENV COVER_WORKERS, default 3)
- Канал задач: буферизованный, размер 100
- Задача: структура { BookID uuid.UUID, Title, AuthorLastName string,
  Attempt int }

API воркера:

- worker.Enqueue(task) — неблокирующий; если канал полон,
  задача дропается с WARN (для MVP приемлемо)
- worker.Stop(ctx) — graceful shutdown

### 9.2. Алгоритм обработки задачи

1. Проверить, есть ли уже covers запись для book_id.
   Если есть и source != 'placeholder' — пропустить.
2. Проверить дневной лимит запросов (см. 9.4). Если исчерпан —
   поставить плейсхолдер, лог WARN, выход.
3. Запрос в OpenLibrary Covers API:
   GET https://covers.openlibrary.org/b/isbn/{isbn}-L.jpg
   Но ISBN у нас нет, поэтому используем Search API:
   GET https://openlibrary.org/search.json?title={title}&author={last_name}
   Берём первый результат с cover_i != null.
   URL обложки: https://covers.openlibrary.org/b/id/{cover_i}-L.jpg
4. Если не найдено — запрос в Google Books:
   GET https://www.googleapis.com/books/v1/volumes?q=intitle:{title}+inauthor:{last_name}
   Берём первый результат с volumeInfo.imageLinks.thumbnail.
   Заменяем http на https, увеличиваем зум, если возможно.
5. Если не найдено ни там, ни там — создать covers запись с
   source = 'placeholder', file_path = '/static/placeholder.jpg'. Выход.
6. Скачать изображение (timeout 10с, максимум 5 МБ).
7. Ресайз: imaging.Resize до ширины 300, потом crop по центру до 300×400.
   Если исходник меньше — апскейл до 300 по ширине, потом crop.
8. Сохранить как JPEG (quality 85) в /uploads/covers/{book_id}.jpg
   (имя файла = UUID книги, чтобы при повторной загрузке перезаписывать).
9. Upsert в covers: INSERT ... ON CONFLICT (book_id) DO UPDATE
   SET file_path, source='auto', updated_at=NOW().
10. Лог INFO с source и duration.

### 9.3. Retry

При ошибке сети/скачивания — повтор через 30 сек, максимум 3 попытки.
После 3 неудач — placeholder, лог ERROR.
Retry реализуется через time.AfterFunc с повторным Enqueue
(Attempt+1 в задаче).

### 9.4. Rate limiting

Дневной лимит: 100 запросов в день (ENV COVER_DAILY_LIMIT, default 100).
Счётчик — атомарный int64 в памяти, сбрасывается в полночь UTC
(горутина-таймер).
Задержка между запросами к внешним API: 1 секунда (time.Sleep перед
каждым HTTP-запросом). Реализуется через общий тикер в пуле — не
более 1 запроса/сек суммарно по всем воркерам.

### 9.5. Плейсхолдер

Файл backend/static/placeholder.jpg (300×400, серо-бежевый фон с
иконкой книги). Embed через go:embed.
При отсутствии обложки — covers.file_path = '/static/placeholder.jpg',
source = 'placeholder'.
Отдаётся эндпоинтом GET /static/placeholder.jpg.

### 9.6. Конфигурация

ENV-переменные:

- COVER_WORKERS (default 3)
- COVER_DAILY_LIMIT (default 100)
- COVER_HTTP_TIMEOUT (default 10s)
- OPENLIBRARY_BASE_URL (default https://openlibrary.org)
- GOOGLE_BOOKS_API_KEY (опционально; без ключа лимит жёстче)

---

## 10. Конвенции кода

### 10.1. Backend

Структура слоёв:

- handlers → services → repositories → db

Правила:

- Хендлеры тонкие: парсят запрос, вызывают сервис, отдают ответ.
  Никакой бизнес-логики.
- Сервисы содержат бизнес-логику и работают с репозиториями через
  интерфейсы (для мока в тестах).
- Репозитории — только SQL, никакой логики.
- Модели (models) — простые структуры без методов.
- Ошибки оборачиваются через fmt.Errorf("...: %w", err) для цепочки.

Нейминг:

- Файлы: snake_case (user_service.go)
- Пакеты: короткие, без подчёркиваний (auth, books)
- Экспортируемые — PascalCase, приватные — camelCase
- Интерфейсы — с суффиксом -er там, где уместно (Reader, UserRepo)

Контекст:

- Все методы, работающие с БД или сетью, принимают ctx context.Context
  первым аргументом
- Таймауты ставятся на уровне хендлера (30с на запрос)

Транзакции:

- Через pgx.Tx, обёртка в repositories.WithTx(ctx, fn)
- Если fn вернул ошибку — rollback, иначе commit

### 10.2. Frontend

Структура:

- pages/ — компоненты страниц, соответствующие маршрутам
- components/ — переиспользуемые (Button, Modal, Card, ...)
- api/ — axios-инстанс, эндпоинты-функции, RTK Query-слайсы
- store/ — Redux-конфиг, слайсы (auth, ui)
- types/ — TS-типы, соответствующие API-контракту (вручную)
- hooks/ — кастомные хуки (useDebounce, useAuth, ...)
- utils/ — чистые функции

Правила:

- Функциональные компоненты + хуки, без классов
- Один компонент — один файл, имя файла = имя компонента (PascalCase.tsx)
- CSS Modules: файл Component.module.css рядом с Component.tsx
- Типы API — в types/api.ts, экспортируются с префиксом (User, Book, UserBook)
- RTK Query теги для инвалидации: 'User', 'UserBook', 'Author', 'Book',
  'Genre', 'Stats', 'AdminStats'
- Никаких any, только unknown с type guard там, где нужно

### 10.3. Git

- Ветки: main (стабильная), dev (интеграция), feature/xxx
- Коммиты: Conventional Commits (feat:, fix:, chore:, docs:, test:, refactor:)
- PR в main — только через ревью, CI должен быть зелёным

### 10.4. ENV-переменные

Файл .env.example в корне:

- POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB, POSTGRES_PORT
- DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME
- JWT_SECRET (мин. 32 символа)
- ADMIN_EMAIL, ADMIN_PASSWORD
- ENV (development | production)
- LOG_LEVEL (DEBUG | INFO | WARN | ERROR)
- FRONTEND_ORIGIN (http://localhost:5173 в dev)
- COVER_WORKERS, COVER_DAILY_LIMIT, COVER_HTTP_TIMEOUT
- GOOGLE_BOOKS_API_KEY (опционально)
- BACKEND_PORT (default 8080)
- VITE_API_URL (для фронта, default /api)

## 11. Frontend

### 11.1. Общие принципы

- SPA на React 18 + TypeScript 5 + Vite 5
- Mobile-first, адаптивность через CSS Modules + медиазапросы
- Стилистика: «старая бумага, дерево», каллиграфические заголовки
- Все API-запросы — через RTK Query, с withCredentials: true
- CSRF-токен читается из cookie при старте и кладётся в Redux
- Токен (access_token) в JS недоступен — HttpOnly
- Markdown-комментарии рендерятся через react-markdown + rehype-sanitize
- Ошибки — через единый компонент Toast/Alert

### 11.2. Маршруты

Публичные:

- /auth — вход/регистрация (качелька)
- * — 404 Not Found

Авторизованные (redirect на /auth, если нет пользователя):

- / — личный кабинет (статистика)
- /books — список книг
- /profile — профиль

Только админ (redirect на / если не админ):

- /admin — админка (с внутренними табами через query ?tab=authors)

Роутинг: React Router v6, guards через компоненты RequireAuth и
RequireAdmin (проверяют store.auth.user).

### 11.3. Дизайн-система

Палитра (CSS-переменные в styles/variables.css):

- --color-paper: #F5E6C8       (фон)
- --color-paper-dark: #E8D5B0  (фон карточек)
- --color-wood: #8B6914        (основной)
- --color-wood-dark: #654321   (тёмный)
- --color-text: #3E2723        (основной текст)
- --color-text-light: #6D4C41  (вторичный)
- --color-accent: #A0522D      (акцент, кнопки)
- --color-white: #FFF8F0       (светлый)
- --color-error: #B22222       (ошибки)
- --color-success: #4A7C2F     (успех)
- --color-shadow: rgba(62, 39, 35, 0.15)

Шрифты (Google Fonts, подключены в index.html):

- Заголовки: Cormorant, serif
- Основной текст: PT Serif, serif

Стилевые компоненты:

- Button — варианты primary (дерево), secondary (контур), danger (красная),
  ghost. Состояния: default, hover, active, disabled, loading
- Input, Textarea — подчёркнутые поля в стиле рукописного текста
- Select — кастомный, с деревянной стрелкой
- Checkbox, Radio
- Card — бумажный фон, лёгкая тень, скруглённые углы 8px
- Modal — затемнённый фон, бумажный блок; на мобильных — fullscreen
- Badge — статусы (прочитано / хочу прочитать)
- Rating — звёзды 1–10 (или цифра, если звёзд мелко)
- Pagination — кнопки Назад/Вперёд + номера
- Spinner — анимированная иконка книги
- Toast — всплывающие уведомления (успех/ошибка)
- Tabs — для админки
- Table — таблица в бумажном стиле
- Tooltip
- EmptyState — «Пока ничего нет» с иллюстрацией

### 11.4. Структура Redux

Store (Redux Toolkit):

- authSlice: { user: User | null, csrfToken: string | null,
  status: 'idle' | 'loading' | 'authenticated' | 'guest' }
- uiSlice: { toasts: Toast[], modals: { bookModal: { open, bookId },
  editModal: { open, mode, data } }, theme: 'paper' }

RTK Query (api/baseApi.ts):

- baseQuery — fetchBaseQuery с baseUrl: import.meta.env.VITE_API_URL,
  credentials: 'include'
- prepareHeaders: добавляет X-CSRF-Token из store, если метод мутирующий
- tagTypes: ['User', 'UserBook', 'Author', 'Book', 'Genre', 'Stats',
  'AdminStats', 'Cover']

Слайсы RTK Query по доменам:

- authApi: register, login, logout, changePassword
- usersApi: getMe, updateMe, deleteMe, getUsers, deleteUser
- myBooksApi: getMyBooks, getMyBook, addMyBook, updateMyBook,
  deleteMyBook, getMyStats
- authorsApi: getAuthors, getAuthor, createAuthor, updateAuthor,
  deleteAuthor, mergeAuthors, getAuthorBooks
- booksApi: getBooks, getBook, createBook, updateBook, deleteBook
- genresApi: getGenres, createGenre, updateGenre, deleteGenre
- coversApi: getCover, uploadCover, deleteCover
- adminApi: getAdminStats

### 11.5. Bootstrap приложения

При загрузке App.tsx:

1. Читаем csrf_token из document.cookie → dispatch(authSlice.setCsrf)
2. Вызываем useGetMeQuery() (GET /api/users/me)
   - 200 → dispatch(authSlice.setUser)
   - 401 → dispatch(authSlice.setGuest)
3. Пока идёт проверка — показываем полноэкранный Spinner
4. После — рендерим роутер

Axios/RTK Query перехватчики ошибок:

- 401 → сброс auth, redirect на /auth (кроме самого /auth)
- 403 → toast «Нет прав»
- 404 → toast «Не найдено»
- 429 → toast «Слишком много запросов, попробуйте позже»
- 500 → toast «Ошибка сервера»

---

## 12. Страницы

### 12.1. /auth — Аутентификация

Layout:

- Центрированная карточка на весь экран (мобильные — на всю ширину)
- Логотип rateBooks сверху
- Качелька (toggle) между «Вход» и «Регистрация» — анимированная
  (CSS transition, слайд 300мс)
- Форма под качелькой
- Ссылка «Забыли пароль?» — не в MVP, не показываем

Форма «Вход»:

- email (input)
- password (input type=password, кнопка «показать»)
- Кнопка «Войти»
- Ошибки под полем (красным), общая ошибка под формой

Форма «Регистрация»:

- username, email, password, confirm_password
- Кнопка «Зарегистрироваться»

Валидация (React Hook Form + Yup):

- email — формат
- password — минимум 8, буква+цифра
- confirm_password — совпадение
- username — 3–50, буквы/цифры/подчёркивание

После успеха — dispatch(setUser), redirect на / (или на /auth?redirect=...).

### 12.2. / — Личный кабинет (статистика)

Layout:

- Header (см. 12.6)
- Заголовок «Здравствуйте, {username}!»
- Секция «Общее» — три карточки:
  - Всего прочитано (total_read)
  - В шорт-листе (total_want_to_read)
  - Средняя оценка (avg_rating, 1 знак)
- Секция «Графики»:
  - Bar chart: книги по годам прочтения (books_by_year)
  - Line chart: средняя оценка по годам (books_by_year)
  - Pie chart: распределение по жанрам (books_by_genre, топ-8 + «Другие»)
  - Bar chart: топ-10 авторов по количеству (top_authors_by_count)
  - Bar chart: книги по годам выпуска (books_by_release_year)
- Секция «Крайние книги»:
  - Самая старая (oldest_book)
  - Самая новая (newest_book)
- Если total_read = 0 — EmptyState «Добавьте первую книгу»

Recharts:

- ResponsiveContainer
- Цвета из палитры (дерево/акцент)
- Tooltip кастомный, бумажный

### 12.3. /books — Список книг

Layout:

- Header
- Панель фильтров (на мобильных — сворачивается в кнопку «Фильтры»)
- Панель сортировки + выбор limit
- Grid карточек
- Pagination внизу

Фильтры:

- Поиск по названию (input, debounce 300мс)
- Жанры — мультиселект (chips)
- Автор — выпадающий список с поиском
- Статус — radio: Все / Прочитано / Хочу прочитать
- Дата прочтения — два date input (from/to)
- Дата выпуска — два date input (from/to)
- Оценка — два number (from/to, 1–10)
- Кнопка «Сбросить фильтры»

Фильтры синхронизируются с URL query-параметрами (чтобы можно было
шарить ссылку). При загрузке страницы — читаются из URL.

Сортировка:
Выпадающий список (значения из API sort):

- По оценке ↓ (default)
- По оценке ↑
- По дате прочтения ↓ / ↑
- По дате выпуска ↓ / ↑
- По названию А-Я / Я-А
- По автору А-Я / Я-А

Выбор limit: 10 / 20 / 50 / 100. Сохраняется в localStorage
(ключ ratebooks.limit). При загрузке — берётся из localStorage.

Карточка книги (в grid):

- Обложка (или плейсхолдер)
- Название (2 строки, ellipsis)
- Автор
- Badge статуса
- Оценка (звёзды или цифра)
- Клик — открыть модалку

Grid:

- < 768px: 1 колонка
- 768–1024px: 2 колонки
- > 1024px: 3–4 колонки (зависит от ширины)
  >

Pagination:

- «Назад», номера страниц (с ellipsis при > 7), «Вперёд»
- Текущая страница — акцентная

Модальное окно просмотра книги:

- Обложка крупно слева, инфо справа (на мобильных — стопкой)
- Название (h2), автор, жанры (chips)
- Дата выпуска
- Badge статуса, оценка, дата прочтения
- Комментарий (Markdown, рендер через react-markdown + rehype-sanitize)
- Кнопки: «Редактировать», «Удалить» (с подтверждением), «Закрыть»

Модальное окно добавления/редактирования (визард из 3 шагов):

Шаг 1 — Выбор автора:

- Живой поиск с debounce 300мс (GET /api/authors?search=)
- Список найденных (карточки с именем, страной, books_count)
- Клик — выбор, переход к шагу 2
- Кнопка «Создать нового автора» — раскрывает форму:
  first_name, last_name, middle_name, birth_date, country, bio
- Кнопка «Назад» (если редактируем — disabled на шаге 1)

Шаг 2 — Выбор книги:

- Список книг выбранного автора (GET /api/authors/{id}/books)
- Клик — выбор, переход к шагу 3
- Кнопка «Создать новую книгу» — форма: title, release_date, genre_ids
- Кнопка «Назад» → шаг 1

Шаг 3 — Заполнение:

- Жанры (мультиселект, можно создать новый — модалка с input)
- Статус: radio «Хочу прочитать» (default) / «Прочитал»
- Если «Прочитал»:
  - Дата прочтения (date, обязательна)
  - Оценка (1–10, звёзды или слайдер, обязательна)
  - Комментарий (textarea, Markdown, опционально, превью-таб)
- Кнопка «Назад» → шаг 2
- Кнопка «Сохранить»

После «Сохранить»:

- Если создаём книгу и не указан cover_path — показываем оверлей
  «Ищем обложку...» на 3 секунды
- Через 3с инвалидируем тег UserBook → RTK Query делает refetch
- Модалка закрывается

Режим редактирования (из модалки просмотра):

- Пропускаем шаги 1–2, сразу шаг 3 с предзаполненными данными
- PUT /api/my-books/{id}

### 12.4. /profile — Профиль

Layout:

- Header
- Карточка «Профиль»:
  - Форма: username, email, birth_date
  - Кнопка «Сохранить»
- Карточка «Смена пароля»:
  - old_password, new_password, confirm_password
  - Кнопка «Сменить пароль»
- Карточка «Опасная зона»:
  - Кнопка «Удалить аккаунт» (danger)
  - Модалка с подтверждением: ввод пароля + чекбокс «Я понимаю,
    что это необратимо»
  - DELETE /api/users/me → logout → redirect на /auth

### 12.5. /admin — Админка

Layout:

- Header
- Tabs: Авторы / Книги / Жанры / Обложки / Пользователи / Статистика
- Активный таб в URL query (?tab=authors)
- Контент таба

Таб «Авторы»:

- Таблица: ID (сокращённый), Имя, Фамилия, Отчество, Страна,
  Дата рождения, Кол-во книг, Действия
- Поиск (input, debounce)
- Пагинация
- Кнопки в строке: «Редактировать», «Удалить»
- Кнопка «Объединить» над таблицей → модалка:
  - Два автокомплита: «Основной автор», «Дубликат»
  - Предпросмотр: что перенесётся (books_count)
  - Кнопка «Объединить» → POST /api/authors/merge

Таб «Книги»:

- Таблица: ID, Название, Автор, Жанры, Дата выпуска, Читателей
- Поиск, фильтр по автору, пагинация
- Кнопки: «Редактировать», «Удалить»

Таб «Жанры»:

- Таблица: ID, Название, Кол-во книг
- Кнопка «Создать» → модалка с input name
- В строке: «Редактировать», «Удалить»

Таб «Обложки»:

- Таблица: Книга (название), Автор, Наличие обложки (да/нет),
  Источник (manual/auto/placeholder), Превью
- Кнопки: «Заменить» (file input), «Удалить»

Таб «Пользователи»:

- Таблица: ID, Username, Email, Дата регистрации, Кол-во книг, Админ?
- Поиск, пагинация
- Кнопка «Удалить» (с подтверждением)
- Себя удалить нельзя — кнопка disabled с tooltip

Таб «Статистика»:

- Четыре карточки: Пользователей, Книг, Авторов, Жанров
- Дополнительно: всего записей user_books

### 12.6. Header (общий для авторизованных страниц)

Слева:

- Логотип rateBooks (кликабельный, ведёт на /)

По центру/справа (desktop):

- Навигация: «Статистика» (/), «Мои книги» (/books), «Профиль» (/profile)
- Если админ — «Админ» (/admin)
- Кнопка «Добавить книгу» (акцентная, ведёт на /books с открытой модалкой)
- Аватар/username с dropdown: Профиль, Выйти

Mobile:

- Бургер-меню, открывает выезжающую панель слева
- В панели — та же навигация + кнопка «Выйти»

### 12.7. 404

Страница «Не найдено» с кнопкой «На главную».

---

## 13. Адаптивность

Брейкпоинты:

- < 480px — маленькие мобильные
- 480–768px — мобильные
- 768–1024px — планшеты
- 1024–1440px — десктоп
- > 1440px — широкий десктоп (контент центрируется, max-width 1280px)
  >

Модалки:

- Мобильные (< 768px): fullscreen, свой header с кнопкой «Закрыть»
- Планшет/десктоп: центрированные, max-width 600–900px (зависит от модалки)

Фильтры на /books:

- Мобильные: сворачиваются в кнопку «Фильтры» → выезжающая панель снизу
- Планшет+: всегда видимы над списком

Таблицы в админке на мобильных:

- Горизонтальный скролл + sticky первая колонка
- Либо карточки вместо таблиц (для таба «Пользователи»)

---

## 14. Markdown-комментарии

Библиотеки: react-markdown, remark-gfm, rehype-sanitize.

Разрешённые теги (whitelist в rehype-sanitize):

- p, br, strong, em, u, s, code, pre, blockquote
- ul, ol, li
- h1–h6 (с ограничением размера через CSS)
- a (с target=_blank и rel=noopener noreferrer)
- img — запрещены (чтобы не грузить внешние картинки)

В редакторе комментария — табы «Написать» / «Превью».

---

## 15. Обработка ошибок на фронте

Глобальный обработчик в baseQuery (RTK Query):

- 401 — dispatch(logout), redirect /auth (кроме /auth)
- 403 — toast.error('Нет прав')
- 404 — toast.error('Не найдено')
- 429 — toast.warning('Слишком много запросов, попробуйте позже')
- 500+ — toast.error('Ошибка сервера, попробуйте позже')
- Сетевые ошибки (нет ответа) — toast.error('Проверьте соединение')

Ошибки валидации (400 VALIDATION_ERROR):

- Если details содержит поля — подсветка конкретных полей формы
- Иначе — общий toast

Формы:

- React Hook Form + Yup
- Ошибки полей — под полем, красным
- Кнопка submit — disabled, пока идёт запрос, со спиннером

---

## 16. Производительность

- RTK Query кэширует ответы (keepUnusedDataFor 60с)
- Инвалидация по тегам после мутаций
- Изображения обложек — lazy loading (loading="lazy")
- Recharts — dynamic import (React.lazy), чтобы не грузить на /auth
- Code splitting по маршрутам через React.lazy
- Комментарии Markdown — рендер только в открытой модалке

---

## 17. Доступность (a11y)

- Все интерактивные элементы — с focus-видимым outline
- Кнопки — с aria-label, если иконка без текста
- Модалки — focus trap, закрытие по Esc, aria-modal=true
- Формы — label связан с input через htmlFor/id
- Контраст текста — минимум AA (проверить палитру)
- Toast — role=status, aria-live=polite

## 18. Деплой

### 18.1. Docker Compose (корень репозитория)

Сервисы:

1. postgres

   - image: postgres:15-alpine
   - env: POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB из .env
   - volume: pgdata:/var/lib/postgresql/data
   - порт наружу НЕ публикуется (доступ только из внутренней сети)
   - healthcheck: pg_isready -U $POSTGRES_USER, interval 5s, retries 5
   - restart: unless-stopped
2. backend

   - build: ./backend
   - env: DB_HOST=postgres, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME,
     JWT_SECRET, ADMIN_EMAIL, ADMIN_PASSWORD, ENV, LOG_LEVEL,
     FRONTEND_ORIGIN, COVER_*, GOOGLE_BOOKS_API_KEY
   - volume: uploads:/app/uploads, logs:/app/logs
   - depends_on: postgres (condition: service_healthy)
   - healthcheck: wget -qO- http://localhost:8080/health, interval 10s
   - restart: unless-stopped
   - наружу порт НЕ публикуется (только через nginx)
3. frontend

   - build: ./frontend (multi-stage: node build → nginx static)
   - зависит от backend
   - наружу порт НЕ публикуется (только через nginx)
4. nginx

   - image: nginx:1.25-alpine
   - volumes: ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro,
     frontend_dist:/usr/share/nginx/html:ro
   - ports: 80:80 (и 443:443 в prod, если настроен TLS)
   - depends_on: backend, frontend
   - restart: unless-stopped

Volumes:

- pgdata
- uploads
- logs
- frontend_dist

### 18.2. Backend Dockerfile (multi-stage)

Stage 1 — builder:

- FROM golang:1.22-alpine
- WORKDIR /app
- COPY go.mod go.sum → RUN go mod download
- COPY . .
- RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/api ./cmd/api

Stage 2 — runtime:

- FROM alpine:3.19
- RUN apk add --no-cache ca-certificates tzdata wget
- WORKDIR /app
- COPY --from=builder /app/bin/api /app/api
- COPY --from=builder /app/static /app/static
- COPY --from=builder /app/migrations /app/migrations
- RUN mkdir -p /app/uploads/covers /app/logs
- EXPOSE 8080
- CMD ["/app/api"]

Миграции применяются на старте приложения (goose.Up) перед запуском
HTTP-сервера. Если миграция упала — приложение не стартует.

### 18.3. Frontend Dockerfile (multi-stage)

Stage 1 — builder:

- FROM node:20-alpine
- WORKDIR /app
- COPY package*.json → RUN npm ci
- COPY . .
- RUN npm run build (результат в /app/dist)

Stage 2 — runtime:

- FROM nginx:1.25-alpine
- COPY --from=builder /app/dist /usr/share/nginx/html
- COPY nginx/frontend.conf /etc/nginx/conf.d/default.conf
- EXPOSE 80

(В общем compose фронт отдаётся через общий nginx, но можно и так.)

### 18.4. Nginx конфигурация (nginx/nginx.conf)

upstream backend { server backend:8080; }

server {
  listen 80;
  server_name _;

  client_max_body_size 5M;

# SPA

  location / {
    root /usr/share/nginx/html;
    try_files $uri $uri/ /index.html;
    add_header Cache-Control "no-cache";
  }

# Статика фронта (js/css с хешем в имени)

  location /assets/ {
    root /usr/share/nginx/html;
    expires 1y;
    add_header Cache-Control "public, immutable";
  }

# API

  location /api/ {
    proxy_pass http://backend;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 60s;
  }

# Обложки и плейсхолдер (публичные)

  location /uploads/ {
    proxy_pass http://backend;
    proxy_set_header Host $host;
    expires 1d;
    add_header Cache-Control "public, max-age=86400";
  }

  location /static/ {
    proxy_pass http://backend;
    proxy_set_header Host $host;
    expires 7d;
  }

# Swagger (только dev)

  location /swagger/ {
    proxy_pass http://backend;
    proxy_set_header Host $host;
  }

# Безопасность

  add_header X-Content-Type-Options "nosniff" always;
  add_header X-Frame-Options "DENY" always;
  add_header Referrer-Policy "strict-origin-when-cross-origin" always;
  add_header Content-Security-Policy "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; script-src 'self'; connect-src 'self'" always;

# gzip

  gzip on;
  gzip_types text/plain text/css application/json application/javascript
             text/xml application/xml image/svg+xml;
  gzip_min_length 1024;
}

### 18.5. ENV и секреты

.env.example в корне со всеми переменными и плейсхолдерами.
.env в .gitignore.
В production JWT_SECRET — минимум 64 случайных символа (openssl rand -hex 32).
ADMIN_PASSWORD — менять после первого входа (или не создавать админа
через seed, а промоутить вручную SQL-запросом).

### 18.6. Первый запуск

1. cp .env.example .env → заполнить переменные
2. docker compose up -d --build
3. Дождаться healthy postgres → backend применит миграции
4. Открыть http://localhost → попасть на /auth

### 18.7. Обновление

1. git pull
2. docker compose up -d --build
3. Миграции применяются автоматически

### 18.8. Бэкапы

- pgdata — volume, бэкапить через pg_dump по крону (документируется
  в README, скрипт не входит в MVP)
- uploads — volume с обложками

---

## 19. Тестирование

### 19.1. Backend: unit-тесты

Покрытие: минимум 70% на пакеты services, validator, coverworker.

Что тестируем:

- Сервисы (services/*) — с моками репозиториев (gomock или ручные моки
  через интерфейсы)
- Валидация входных данных (позитив/негатив по каждому правилу)
- Парсинг ошибок БД (pgconn.PgError → AppError)
- Логика воркера обложек: обработка rate limit, retry, выбор источника
  (с httptest-сервером вместо реальных API)
- Хэширование паролей, генерация/валидация JWT
- CSRF-проверка, чтение cookie

Библиотеки: testify (assert, require), testify/mock или gomock.

Расположение: рядом с тестируемым файлом (user_service_test.go).

Запуск: go test ./... -race -cover

### 19.2. Backend: интеграционные тесты

Покрытие: все эндпоинты (handlers), минимум 60% на пакет handlers.

Инфраструктура: testcontainers-go поднимает реальный PostgreSQL 15.
Миграции прогоняются на старте теста. Тестовая БД чистится между
тестами (TRUNCATE ... RESTART IDENTITY CASCADE).

Что тестируем:

- Полный флоу регистрации → логина → доступа к защищённому ресурсу
- Все CRUD-операции по эндпоинтам с проверкой БД
- Валидация: невалидные данные → 400 с правильным details
- Авторизация: без токена → 401, чужой ресурс → 404, не админ → 403
- CSRF: без заголовка → 403
- Rate limit: 6-й логин → 429
- Merge авторов: полный флоу с проверкой переноса книг, user_books, covers
- Soft delete: книга deleted_at, user_books тоже deleted_at
- Пагинация, фильтры, сортировки (проверяем SQL-запросы дают верный
  порядок/набор)

Структура:

- testutil/ — хелперы (SetupTestDB, RegisterTestUser, ...)
- handlers/*_test.go — по файлу на группу эндпоинтов

Запуск: go test ./... -tags=integration

### 19.3. Backend: CI (GitHub Actions)

Файл .github/workflows/ci.yml

Триггеры: push в main/dev, pull_request в main.

Шаги:

1. checkout
2. setup-go 1.22
3. cache go modules
4. go mod download
5. golangci-lint run ./... (конфиг .golangci.yml)
6. go test ./... -race -coverprofile=coverage.out (unit)
7. go test ./... -tags=integration -race (интеграционные; testcontainers
   работает в Actions из коробки, docker доступен)
8. go tool cover -func=coverage.out
9. (опционально) загрузка покрытия в Codecov
10. Проверка, что покрытие unit ≥ 70% (скрипт падает, если меньше)

Матрица: только ubuntu-latest, Go 1.22 (без матрицы по версиям для MVP).

### 19.4. Frontend: тесты

По решению — тесты на фронте не пишем в рамках MVP.
Проверка вручную по чек-листу приёмки (см. раздел 20).

### 19.5. Что НЕ тестируем

- Реальные запросы к OpenLibrary и Google Books (заменяются httptest)
- Реальный ресайз изображений (только проверка, что файл создан и валиден)
- Nginx-конфиг (проверяется вручную)

---

## 20. Приёмка

### 20.1. Backend — чек-лист

Аутентификация:

- [ ] POST /api/auth/register создаёт пользователя, ставит cookie
- [ ] POST /api/auth/register с занятым email → 409
- [ ] POST /api/auth/login с верными данными → 200, cookie
- [ ] POST /api/auth/login с неверными → 401
- [ ] POST /api/auth/login 6-й раз за минуту → 429
- [ ] POST /api/auth/logout очищает cookie → 204
- [ ] PUT /api/auth/password меняет пароль, старый не работает
- [ ] PUT /api/auth/password с неверным old_password → 401

Пользователи:

- [ ] GET /api/users/me возвращает текущего
- [ ] PUT /api/users/me обновляет, проверяет уникальность
- [ ] DELETE /api/users/me удаляет, подтверждая паролем
- [ ] GET /api/users доступен только админу
- [ ] DELETE /api/users/{id} доступен только админу, себя нельзя

Личная библиотека:

- [ ] GET /api/my-books возвращает только свои книги
- [ ] Все фильтры работают (status, genre_ids, author_id, даты, рейтинг, search)
- [ ] Все сортировки работают
- [ ] Пагинация: total, page, limit корректны
- [ ] POST /api/my-books — три варианта тела работают
- [ ] POST при дубликате книги → 409
- [ ] POST с want_to_read игнорирует rating/read_date/comment
- [ ] POST с read требует rating и read_date
- [ ] GET /api/my-books/{id} чужой записи → 404
- [ ] PUT /api/my-books/{id} обновляет
- [ ] DELETE /api/my-books/{id} — soft delete
- [ ] GET /api/my-books/stats возвращает все агрегаты корректно
- [ ] top_authors — ровно 10

Справочники:

- [ ] GET /api/authors с поиском, пагинацией
- [ ] POST /api/authors доступен авторизованному
- [ ] PUT/DELETE /api/authors — только админ
- [ ] POST /api/authors/merge переносит книги, объединяет дубли, переносит обложку
- [ ] После merge дубликат deleted_at, книги на основном
- [ ] GET /api/books возвращает только книги пользователя (не админ)
- [ ] Админ с ?scope=all видит всё
- [ ] CRUD книг, жанров
- [ ] GET /api/genres отдаёт books_count
- [ ] POST /api/covers/{id} загружает, ресайзит, source=manual
- [ ] DELETE /api/covers/{id} удаляет файл и запись
- [ ] GET /api/covers/{id} без обложки → 404

Админ:

- [ ] GET /api/admin/stats возвращает все счётчики
- [ ] Soft delete книги → user_books тоже deleted
- [ ] Soft delete автора → книги и user_books deleted

Воркер обложек:

- [ ] При POST /api/my-books с новой книгой задача ставится в очередь
- [ ] POST возвращает 201 сразу, cover_path=null
- [ ] Через несколько секунд cover_path заполнен (source=auto)
- [ ] При отсутствии в API → placeholder
- [ ] Дневной лимит соблюдается
- [ ] Задержка 1 сек между запросами

Общее:

- [ ] /health возвращает 200 с db:ok
- [ ] Swagger доступен на /swagger/
- [ ] Все ошибки в едином формате
- [ ] Логи пишутся в stdout и файл
- [ ] CORS: запрос с неверного origin отклоняется
- [ ] CSRF: POST без X-CSRF-Token → 403
- [ ] JWT с истёкшим сроком → 401

### 20.2. Frontend — чек-лист

Аутентификация:

- [ ] /auth показывает качельку Вход/Регистрация
- [ ] Переключение анимировано
- [ ] Валидация форм на клиенте
- [ ] Успешный вход → redirect на /
- [ ] Ошибка входа → сообщение под формой

Личный кабинет:

- [ ] Приветствие с username
- [ ] Карточки total_read, total_want_to_read, avg_rating
- [ ] 5 диаграмм рендерятся с данными
- [ ] oldest_book и newest_book показаны
- [ ] EmptyState при 0 книг

Список книг:

- [ ] Grid 1/2/3-4 колонки по брейкпоинтам
- [ ] Карточки с обложкой/плейсхолдером, названием, автором, badge, рейтингом
- [ ] Клик → модалка
- [ ] Все фильтры работают и синхронизируются с URL
- [ ] Сортировка работает
- [ ] Пагинация, limit сохраняется в localStorage
- [ ] «Сбросить фильтры» очищает всё

Модалка книги:

- [ ] Показывает все поля
- [ ] Комментарий рендерится как Markdown (санитизирован)
- [ ] Кнопки «Редактировать», «Удалить», «Закрыть»
- [ ] Удаление с подтверждением

Визард добавления:

- [ ] Шаг 1: поиск автора, кнопка «Создать нового»
- [ ] Шаг 2: список книг автора, «Создать новую»
- [ ] Шаг 3: жанры, статус, условные поля для «Прочитал»
- [ ] Кнопки «Назад» работают
- [ ] После сохранения — оверлей «Ищем обложку...» на 3с
- [ ] Список обновляется

Профиль:

- [ ] Форма профиля, сохранение
- [ ] Смена пароля
- [ ] Удаление аккаунта с подтверждением

Админка:

- [ ] Табы переключаются, состояние в URL
- [ ] Все таблицы с пагинацией и поиском
- [ ] CRUD авторов, книг, жанров
- [ ] Merge авторов работает
- [ ] Загрузка/удаление обложек
- [ ] Удаление пользователей (себя нельзя)
- [ ] Статистика

Общее:

- [ ] Адаптивность: mobile/tablet/desktop
- [ ] Бургер-меню на мобильных
- [ ] Фильтры сворачиваются на мобильных
- [ ] 401 → redirect на /auth
- [ ] Toast-уведомления об ошибках
- [ ] Палитра и шрифты соответствуют дизайну
- [ ] 404-страница

### 20.3. Интеграция

- [ ] docker compose up -d --build поднимает всё за < 2 мин
- [ ] http://localhost открывает фронт
- [ ] Регистрация → добавление книги → обложка появляется → статистика
- [ ] Админ видит админку, обычный — нет
- [ ] Перезапуск контейнеров сохраняет данные (volumes)

---

## 21. Глоссарий

- user_book — запись в личной библиотеке (связь user + book + метаданные)
- book — книга в общем каталоге
- author — автор в общем каталоге
- genre — жанр в общем каталоге
- cover — обложка книги (1:1)
- soft delete — пометка deleted_at, данные остаются
- hard delete — физическое удаление строки
- CSRF-токен — значение в cookie csrf_token, дублируется в заголовке
- access_token — JWT в HttpOnly cookie
- merge авторов — объединение дубликатов с переносом книг и user_books

---

## 22. Что вне MVP (backlog)

- Refresh-токены
- Восстановление пароля по email
- Загрузка книг файлами (EPUB/PDF)
- Экспорт библиотеки (CSV, JSON)
- Публичные профили и шеринг
- Рекомендации
- Полнотекстовый поиск по комментариям
- Мультиязычность (i18n)
- Тёмная тема
- Мобильное приложение
- Websocket-уведомления о готовности обложки
- Аудит-лог админ-действий
- Восстановление soft-deleted записей через админку
