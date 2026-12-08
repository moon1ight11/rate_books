-- +goose Up
-- +goose StatementBegin
INSERT INTO
    genres (id, name)
VALUES
    (gen_random_uuid (), 'Фантастика'),
    (gen_random_uuid (), 'Детектив'),
    (gen_random_uuid (), 'Роман'),
    (gen_random_uuid (), 'Фэнтези'),
    (gen_random_uuid (), 'Научпоп'),
    (gen_random_uuid (), 'История'),
    (gen_random_uuid (), 'Биография'),
    (gen_random_uuid (), 'Поэзия'),
    (gen_random_uuid (), 'Драма'),
    (gen_random_uuid (), 'Триллер'),
    (gen_random_uuid (), 'Ужасы'),
    (gen_random_uuid (), 'Приключения'),
    (gen_random_uuid (), 'Классика'),
    (gen_random_uuid (), 'Современная проза'),
    (gen_random_uuid (), 'Антиутопия'),
    (gen_random_uuid (), 'Психология'),
    (gen_random_uuid (), 'Философия'),
    (gen_random_uuid (), 'Религия'),
    (gen_random_uuid (), 'Бизнес'),
    (gen_random_uuid (), 'Саморазвитие') ON CONFLICT (name)
DO NOTHING;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM genres
WHERE
    name IN (
        'Фантастика',
        'Детектив',
        'Роман',
        'Фэнтези',
        'Научпоп',
        'История',
        'Биография',
        'Поэзия',
        'Драма',
        'Триллер',
        'Ужасы',
        'Приключения',
        'Классика',
        'Современная проза',
        'Антиутопия',
        'Психология',
        'Философия',
        'Религия',
        'Бизнес',
        'Саморазвитие'
    );

-- +goose StatementEnd