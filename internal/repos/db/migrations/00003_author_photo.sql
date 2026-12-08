-- +goose Up
-- +goose StatementBegin
ALTER TABLE authors ADD COLUMN photo_path VARCHAR(255) NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE authors DROP COLUMN photo_path;
-- +goose StatementEnd
