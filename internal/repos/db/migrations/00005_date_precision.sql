-- +goose Up
-- +goose StatementBegin
ALTER TABLE books ADD COLUMN release_date_precision VARCHAR(10) NOT NULL DEFAULT 'day'
    CHECK (release_date_precision IN ('day', 'month', 'year'));

ALTER TABLE authors ADD COLUMN birth_date_precision VARCHAR(10) NULL
    CHECK (birth_date_precision IN ('day', 'month', 'year'));

ALTER TABLE user_books ADD COLUMN read_date_precision VARCHAR(10) NULL
    CHECK (read_date_precision IN ('day', 'month', 'year'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE user_books DROP COLUMN read_date_precision;
ALTER TABLE authors DROP COLUMN birth_date_precision;
ALTER TABLE books DROP COLUMN release_date_precision;
-- +goose StatementEnd
