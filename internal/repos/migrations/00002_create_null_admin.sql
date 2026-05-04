-- +goose Up
-- +goose StatementBegin
INSERT INTO
    rate_books.users (id, name, email, password, role)
VALUES
    (
        '00000000-0000-0000-0000-000000000001',
        'ZeroAdmin',
        'fedorchervak@gmail.com',
        '112900',
        'Admin'
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM rate_books.users
WHERE
    id = '00000000-0000-0000-0000-000000000001';

-- +goose StatementEnd