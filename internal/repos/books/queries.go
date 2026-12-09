package books

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"rate_books/internal/models"
	"rate_books/internal/repos/db"
)

func (r *bookRepo) conn(ctx context.Context) db.Querier {
	return db.Conn(ctx, r.pool)
}

func (r *bookGenreRepo) conn(ctx context.Context) db.Querier {
	return db.Conn(ctx, r.pool)
}

func (r *bookRepo) Create(ctx context.Context, b *models.Book) error {
	const q = `
		INSERT INTO books (id, title, author_id, release_date, release_date_precision, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at`
	return r.conn(ctx).QueryRow(ctx, q,
		b.ID, b.Title, b.AuthorID, b.ReleaseDate, b.ReleaseDatePrecision, b.CreatedBy,
	).Scan(&b.CreatedAt, &b.UpdatedAt)
}

func (r *bookRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Book, error) {
	const q = `
		SELECT b.id, b.title, b.author_id, b.release_date, b.release_date_precision, b.created_by,
		       b.deleted_at, b.created_at, b.updated_at,
		       a.id, a.first_name, a.last_name, a.middle_name,
		       c.file_path,
		       (SELECT COUNT(*) FROM user_books ub
		        WHERE ub.book_id = b.id AND ub.deleted_at IS NULL) AS readers_count
		FROM books b
		JOIN authors a ON a.id = b.author_id
		LEFT JOIN covers c ON c.book_id = b.id
		WHERE b.id = $1 AND b.deleted_at IS NULL`
	return r.scanBookWithAuthor(ctx, q, id)
}

func (r *bookRepo) Update(ctx context.Context, b *models.Book) error {
	const q = `
		UPDATE books
		SET title = $2, author_id = $3, release_date = $4, release_date_precision = $5
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING updated_at`
	return r.conn(ctx).QueryRow(ctx, q,
		b.ID, b.Title, b.AuthorID, b.ReleaseDate, b.ReleaseDatePrecision,
	).Scan(&b.UpdatedAt)
}

func (r *bookRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx,
		`UPDATE books SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	return err
}

func (r *bookRepo) SoftDeleteByAuthor(ctx context.Context, authorID uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx,
		`UPDATE books SET deleted_at = NOW() WHERE author_id = $1 AND deleted_at IS NULL`, authorID)
	return err
}

func (r *bookRepo) MoveToAuthor(ctx context.Context, bookID, authorID uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx,
		`UPDATE books SET author_id = $2 WHERE id = $1`, bookID, authorID)
	return err
}

func (r *bookRepo) FindByTitleAndAuthor(ctx context.Context, title string, authorID uuid.UUID) (*models.Book, error) {
	const q = `
		SELECT id, title, author_id, release_date, created_by, deleted_at, created_at, updated_at
		FROM books
		WHERE title = $1 AND author_id = $2 AND deleted_at IS NULL
		LIMIT 1`
	b := &models.Book{}
	err := r.conn(ctx).QueryRow(ctx, q, title, authorID).Scan(
		&b.ID, &b.Title, &b.AuthorID, &b.ReleaseDate, &b.CreatedBy,
		&b.DeletedAt, &b.CreatedAt, &b.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, db.ErrNotFound
	}
	return b, err
}

func (r *bookRepo) List(ctx context.Context, f BookFilter, page, limit int) ([]*models.Book, int, error) {
	var (
		conds []string
		args  []any
	)
	conds = append(conds, "b.deleted_at IS NULL")

	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	if f.Search != "" {
		conds = append(conds, "b.title ILIKE "+addArg("%"+f.Search+"%"))
	}
	if f.AuthorID != nil {
		conds = append(conds, "b.author_id = "+addArg(*f.AuthorID))
	}
	if f.GenreID != nil {
		conds = append(conds, "EXISTS (SELECT 1 FROM book_genres bg WHERE bg.book_id = b.id AND bg.genre_id = "+addArg(*f.GenreID)+")")
	}
	if !f.ScopeAll && f.VisibleToUserID != nil {
		conds = append(conds, "EXISTS (SELECT 1 FROM user_books ub WHERE ub.book_id = b.id AND ub.user_id = "+addArg(*f.VisibleToUserID)+" AND ub.deleted_at IS NULL)")
	}

	where := " WHERE " + strings.Join(conds, " AND ")

	countQ := `SELECT COUNT(*) FROM books b` + where
	var total int
	if err := r.conn(ctx).QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQ := `
		SELECT b.id, b.title, b.author_id, b.release_date, b.release_date_precision, b.created_by,
		       b.deleted_at, b.created_at, b.updated_at,
		       a.id, a.first_name, a.last_name, a.middle_name,
		       c.file_path,
		       (SELECT COUNT(*) FROM user_books ub
		        WHERE ub.book_id = b.id AND ub.deleted_at IS NULL) AS readers_count
		FROM books b
		JOIN authors a ON a.id = b.author_id
		LEFT JOIN covers c ON c.book_id = b.id` + where + `
		ORDER BY b.title ASC
		LIMIT ` + addArg(limit) + ` OFFSET ` + addArg((page-1)*limit)

	rows, err := r.conn(ctx).Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*models.Book
	for rows.Next() {
		b := &models.Book{Author: &models.Author{}}
		var coverPath *string
		err := rows.Scan(
			&b.ID, &b.Title, &b.AuthorID, &b.ReleaseDate, &b.ReleaseDatePrecision, &b.CreatedBy,
			&b.DeletedAt, &b.CreatedAt, &b.UpdatedAt,
			&b.Author.ID, &b.Author.FirstName, &b.Author.LastName, &b.Author.MiddleName,
			&coverPath, &b.ReadersCnt,
		)
		if err != nil {
			return nil, 0, err
		}
		b.CoverPath = coverPath
		out = append(out, b)
	}
	return out, total, rows.Err()
}

func (r *bookRepo) scanBookWithAuthor(ctx context.Context, q string, args ...any) (*models.Book, error) {
	b := &models.Book{Author: &models.Author{}}
	var coverPath *string
	err := r.conn(ctx).QueryRow(ctx, q, args...).Scan(
		&b.ID, &b.Title, &b.AuthorID, &b.ReleaseDate, &b.ReleaseDatePrecision, &b.CreatedBy,
		&b.DeletedAt, &b.CreatedAt, &b.UpdatedAt,
		&b.Author.ID, &b.Author.FirstName, &b.Author.LastName, &b.Author.MiddleName,
		&coverPath, &b.ReadersCnt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, db.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	b.CoverPath = coverPath

	genres, err := r.loadGenres(ctx, b.ID)
	if err != nil {
		return nil, err
	}
	b.Genres = genres
	return b, nil
}

func (r *bookRepo) loadGenres(ctx context.Context, bookID uuid.UUID) ([]models.Genre, error) {
	const q = `SELECT g.id, g.name FROM genres g
	           JOIN book_genres bg ON bg.genre_id = g.id
	           WHERE bg.book_id = $1 ORDER BY g.name`
	rows, err := r.conn(ctx).Query(ctx, q, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Genre
	for rows.Next() {
		var g models.Genre
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *bookGenreRepo) AddBatch(ctx context.Context, bookID uuid.UUID, genreIDs []uuid.UUID) error {
	if len(genreIDs) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, gid := range genreIDs {
		batch.Queue(`INSERT INTO book_genres (book_id, genre_id) VALUES ($1, $2)
		             ON CONFLICT DO NOTHING`, bookID, gid)
	}
	br := r.conn(ctx).SendBatch(ctx, batch)
	return br.Close()
}

func (r *bookGenreRepo) Replace(ctx context.Context, bookID uuid.UUID, genreIDs []uuid.UUID) error {
	q := r.conn(ctx)
	if _, err := q.Exec(ctx, `DELETE FROM book_genres WHERE book_id = $1`, bookID); err != nil {
		return err
	}
	if len(genreIDs) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, gid := range genreIDs {
		batch.Queue(`INSERT INTO book_genres (book_id, genre_id) VALUES ($1, $2)
		             ON CONFLICT DO NOTHING`, bookID, gid)
	}
	br := q.SendBatch(ctx, batch)
	return br.Close()
}

func (r *bookGenreRepo) DeleteByBook(ctx context.Context, bookID uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx, `DELETE FROM book_genres WHERE book_id = $1`, bookID)
	return err
}

func (r *bookGenreRepo) MoveWithConflictIgnore(ctx context.Context, fromBookID, toBookID uuid.UUID) error {
	const q = `
		INSERT INTO book_genres (book_id, genre_id)
		SELECT $2, genre_id FROM book_genres WHERE book_id = $1
		ON CONFLICT DO NOTHING`
	_, err := r.conn(ctx).Exec(ctx, q, fromBookID, toBookID)
	return err
}
