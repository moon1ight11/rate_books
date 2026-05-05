-- +goose Up
-- +goose StatementBegin
INSERT INTO
    rate_books.users (id, name, email, password, role)
VALUES
    (
        '00000000-0000-0000-0000-000000000001',
        'ZeroAdmin',
        'zeroadmin@gmail.com',
        '$2a$10$pbR2sGuX1QPCRTdoOvvxJeRgsD1s9l2JvQv6QkHOzrMM/ihXEIyNK',
        'Admin'
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM rate_books.users
WHERE
    id = '00000000-0000-0000-0000-000000000001';

-- +goose StatementEnd