-- +goose Up
-- +goose StatementBegin
CREATE
OR REPLACE FUNCTION set_updated_at () RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE
    users (
        id UUID PRIMARY KEY,
        username VARCHAR(50) NOT NULL UNIQUE,
        email VARCHAR(255) NOT NULL UNIQUE,
        password_hash VARCHAR(255) NOT NULL,
        birth_date DATE NULL,
        is_admin BOOLEAN NOT NULL DEFAULT FALSE,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE TRIGGER users_updated_at BEFORE
UPDATE ON users FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

CREATE TABLE
    genres (
        id UUID PRIMARY KEY,
        name VARCHAR(100) NOT NULL UNIQUE,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE TRIGGER genres_updated_at BEFORE
UPDATE ON genres FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

CREATE TABLE
    authors (
        id UUID PRIMARY KEY,
        first_name VARCHAR(100) NOT NULL,
        last_name VARCHAR(100) NOT NULL,
        middle_name VARCHAR(100) NULL,
        birth_date DATE NULL,
        country VARCHAR(100) NULL,
        bio TEXT NULL,
        created_by UUID NULL REFERENCES users (id) ON DELETE SET NULL,
        deleted_at TIMESTAMPTZ NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE TRIGGER authors_updated_at BEFORE
UPDATE ON authors FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

CREATE INDEX idx_authors_last_name ON authors (last_name);

CREATE INDEX idx_authors_deleted_at ON authors (deleted_at)
WHERE
    deleted_at IS NULL;

CREATE INDEX idx_authors_search ON authors USING GIN (
    to_tsvector(
        'simple',
        COALESCE(first_name, '') || ' ' || COALESCE(last_name, '') || ' ' || COALESCE(middle_name, '')
    )
);

CREATE TABLE
    books (
        id UUID PRIMARY KEY,
        title VARCHAR(255) NOT NULL,
        author_id UUID NOT NULL REFERENCES authors (id) ON DELETE RESTRICT,
        release_date DATE NULL,
        created_by UUID NULL REFERENCES users (id) ON DELETE SET NULL,
        deleted_at TIMESTAMPTZ NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE TRIGGER books_updated_at BEFORE
UPDATE ON books FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

CREATE INDEX idx_books_author_id ON books (author_id);

CREATE INDEX idx_books_title ON books (title);

CREATE INDEX idx_books_deleted_at ON books (deleted_at)
WHERE
    deleted_at IS NULL;

CREATE TABLE
    book_genres (
        book_id UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
        genre_id UUID NOT NULL REFERENCES genres (id) ON DELETE CASCADE,
        PRIMARY KEY (book_id, genre_id)
    );

CREATE INDEX idx_book_genres_genre_id ON book_genres (genre_id);

CREATE TABLE
    covers (
        book_id UUID PRIMARY KEY REFERENCES books (id) ON DELETE CASCADE,
        file_path VARCHAR(255) NOT NULL,
        source VARCHAR(20) NOT NULL CHECK (source IN ('manual', 'auto', 'placeholder')),
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE TRIGGER covers_updated_at BEFORE
UPDATE ON covers FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

CREATE TABLE
    user_books (
        id UUID PRIMARY KEY,
        user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
        book_id UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
        status VARCHAR(20) NOT NULL DEFAULT 'want_to_read' CHECK (status IN ('want_to_read', 'read')),
        rating INTEGER NULL CHECK (
            rating >= 1
            AND rating <= 10
        ),
        read_date DATE NULL,
        comment TEXT NULL,
        deleted_at TIMESTAMPTZ NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        UNIQUE (user_id, book_id)
    );

CREATE TRIGGER user_books_updated_at BEFORE
UPDATE ON user_books FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

CREATE INDEX idx_user_books_user_id ON user_books (user_id);

CREATE INDEX idx_user_books_book_id ON user_books (book_id);

CREATE INDEX idx_user_books_status ON user_books (status);

CREATE INDEX idx_user_books_rating ON user_books (rating);

CREATE INDEX idx_user_books_read_date ON user_books (read_date);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_books;

DROP TABLE IF EXISTS covers;

DROP TABLE IF EXISTS book_genres;

DROP TABLE IF EXISTS books;

DROP TABLE IF EXISTS authors;

DROP TABLE IF EXISTS genres;

DROP TABLE IF EXISTS users;

DROP FUNCTION IF EXISTS set_updated_at ();

-- +goose StatementEnd