-- +goose Up
-- +goose StatementBegin
CREATE TABLE cover_candidates (
    book_id UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    idx INTEGER NOT NULL,
    file_path VARCHAR(255) NOT NULL,
    source VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (book_id, idx)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS cover_candidates;
-- +goose StatementEnd
