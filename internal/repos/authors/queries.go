package authors

import (
	"context"
	"errors"

	"rate_books/internal/models"
	"rate_books/internal/repos/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *authorRepo) conn(ctx context.Context) db.Querier {
	return db.Conn(ctx, r.pool)
}

func (r *authorRepo) Create(ctx context.Context, a *models.Author) error {
	const q = `
		INSERT INTO authors (id, first_name, last_name, middle_name, birth_date, birth_date_precision, country, bio, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at`
	return r.conn(ctx).QueryRow(ctx, q,
		a.ID, a.FirstName, a.LastName, a.MiddleName,
		a.BirthDate, a.BirthDatePrecision, a.Country, a.Bio, a.CreatedBy,
	).Scan(&a.CreatedAt, &a.UpdatedAt)
}

func (r *authorRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Author, error) {
	const q = `
		SELECT a.id, a.first_name, a.last_name, a.middle_name, a.birth_date, a.birth_date_precision,
		       a.country, a.bio, a.created_by, a.deleted_at, a.created_at, a.updated_at,
		       COUNT(b.id) FILTER (WHERE b.deleted_at IS NULL) AS books_count,
		       a.photo_path
		FROM authors a
		LEFT JOIN books b ON b.author_id = a.id
		WHERE a.id = $1 AND a.deleted_at IS NULL
		GROUP BY a.id`
	return scanAuthor(r.conn(ctx).QueryRow(ctx, q, id))
}

func (r *authorRepo) Update(ctx context.Context, a *models.Author) error {
	const q = `
		UPDATE authors
		SET first_name = $2, last_name = $3, middle_name = $4,
		    birth_date = $5, birth_date_precision = $6, country = $7, bio = $8
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING updated_at`
	return r.conn(ctx).QueryRow(ctx, q,
		a.ID, a.FirstName, a.LastName, a.MiddleName,
		a.BirthDate, a.BirthDatePrecision, a.Country, a.Bio,
	).Scan(&a.UpdatedAt)
}

func (r *authorRepo) UpdatePhoto(ctx context.Context, id uuid.UUID, path *string) error {
	_, err := r.conn(ctx).Exec(ctx,
		`UPDATE authors SET photo_path = $2 WHERE id = $1 AND deleted_at IS NULL`, id, path)
	return err
}

func (r *authorRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx,
		`UPDATE authors SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	return err
}

func (r *authorRepo) List(ctx context.Context, search string, page, limit int) ([]*models.Author, int, error) {
	offset := (page - 1) * limit
	args := []any{}
	where := ` WHERE a.deleted_at IS NULL`
	if search != "" {
		where += ` AND (a.first_name ILIKE $1 OR a.last_name ILIKE $1 OR COALESCE(a.middle_name,'') ILIKE $1)`
		args = append(args, "%"+search+"%")
	}

	countQ := `SELECT COUNT(*) FROM authors a` + where
	var total int
	if err := r.conn(ctx).QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQ := `
		SELECT a.id, a.first_name, a.last_name, a.middle_name, a.birth_date, a.birth_date_precision,
		       a.country, a.bio, a.created_by, a.deleted_at, a.created_at, a.updated_at,
		       COUNT(b.id) FILTER (WHERE b.deleted_at IS NULL) AS books_count,
		       a.photo_path
		FROM authors a
		LEFT JOIN books b ON b.author_id = a.id` + where + `
		GROUP BY a.id
		ORDER BY a.last_name ASC, a.first_name ASC
		LIMIT ` + db.ArgIdx(len(args)+1) + ` OFFSET ` + db.ArgIdx(len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.conn(ctx).Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*models.Author
	for rows.Next() {
		a, err := scanAuthor(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, a)
	}
	return out, total, rows.Err()
}

func (r *authorRepo) ListBooks(ctx context.Context, authorID uuid.UUID, page, limit int) ([]*models.Book, int, error) {
	offset := (page - 1) * limit
	const countQ = `SELECT COUNT(*) FROM books WHERE author_id = $1 AND deleted_at IS NULL`
	var total int
	if err := r.conn(ctx).QueryRow(ctx, countQ, authorID).Scan(&total); err != nil {
		return nil, 0, err
	}
	const q = `
		SELECT b.id, b.title, b.author_id, b.release_date, b.created_by, b.deleted_at, b.created_at, b.updated_at,
		       (SELECT COUNT(*) FROM user_books ub
		        WHERE ub.book_id = b.id AND ub.deleted_at IS NULL) AS readers_count
		FROM books b
		WHERE b.author_id = $1 AND b.deleted_at IS NULL
		ORDER BY b.title ASC
		LIMIT $2 OFFSET $3`
	rows, err := r.conn(ctx).Query(ctx, q, authorID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*models.Book
	for rows.Next() {
		b := &models.Book{}
		if err := rows.Scan(&b.ID, &b.Title, &b.AuthorID, &b.ReleaseDate,
			&b.CreatedBy, &b.DeletedAt, &b.CreatedAt, &b.UpdatedAt, &b.ReadersCnt); err != nil {
			return nil, 0, err
		}
		out = append(out, b)
	}
	return out, total, rows.Err()
}

func scanAuthor(row db.RowScanner) (*models.Author, error) {
	var a models.Author
	err := row.Scan(&a.ID, &a.FirstName, &a.LastName, &a.MiddleName,
		&a.BirthDate, &a.BirthDatePrecision, &a.Country, &a.Bio, &a.CreatedBy,
		&a.DeletedAt, &a.CreatedAt, &a.UpdatedAt, &a.BooksCount, &a.PhotoPath)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, db.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}
