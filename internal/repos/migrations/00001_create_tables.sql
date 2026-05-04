-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS rate_books;

CREATE TYPE rate_books.ROLES AS ENUM ('Basic', 'Admin');

CREATE TABLE
    rate_books.users (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        name VARCHAR NOT NULL,
        email VARCHAR NOT NULL UNIQUE,
        password VARCHAR NOT NULL,
        role rate_books.ROLES NOT NULL DEFAULT 'Basic',
        created_at TIMESTAMPTZ DEFAULT now (),
        updated_at TIMESTAMPTZ
    );
CREATE INDEX idx_users_name ON rate_books.users (name);
CREATE INDEX idx_users_email ON rate_books.users (email);

CREATE TABLE
    rate_books.authors (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        surname VARCHAR NOT NULL,
        name VARCHAR NOT NULL,
        country VARCHAR,
        year_born INTEGER,
        description TEXT,
        created_at TIMESTAMPTZ DEFAULT now (),
        updated_at TIMESTAMPTZ
    );
CREATE INDEX idx_authors_name ON rate_books.authors (surname, name);
CREATE INDEX idx_authors_country ON rate_books.authors (country);

CREATE TABLE
    rate_books.books (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        title VARCHAR NOT NULL,
        author_id UUID REFERENCES rate_books.authors (id) ON DELETE CASCADE,
        genre VARCHAR,
        user_id UUID REFERENCES rate_books.users (id) ON DELETE CASCADE,
        year_public INTEGER,
        year_read INTEGER NOT NULL,
        grade INTEGER NOT NULL,
        description TEXT,
        created_at TIMESTAMPTZ DEFAULT now (),
        updated_at TIMESTAMPTZ
    );
CREATE INDEX idx_books_title ON rate_books.books (title);
CREATE INDEX idx_books_author_id ON rate_books.books (author_id);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS rate_books.books;
DROP TABLE IF EXISTS rate_books.authors;
DROP TABLE IF EXISTS rate_books.users;

DROP TYPE IF EXISTS rate_books.ROLES;

DROP SCHEMA IF EXISTS rate_books;
-- +goose StatementEnd