package covers

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"rate_books/internal/models"
	"rate_books/internal/repos/db"
)

func (r *coverRepo) conn(ctx context.Context) db.Querier {
	return db.Conn(ctx, r.pool)
}

func (r *coverRepo) Get(ctx context.Context, bookID uuid.UUID) (*models.Cover, error) {
	const q = `SELECT book_id, file_path, source, created_at, updated_at
	           FROM covers WHERE book_id = $1`
	c := &models.Cover{}
	err := r.conn(ctx).QueryRow(ctx, q, bookID).Scan(
		&c.BookID, &c.FilePath, &c.Source, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, db.ErrNotFound
	}
	return c, err
}

func (r *coverRepo) Upsert(ctx context.Context, c *models.Cover) error {
	const q = `
		INSERT INTO covers (book_id, file_path, source)
		VALUES ($1, $2, $3)
		ON CONFLICT (book_id) DO UPDATE
		SET file_path = EXCLUDED.file_path,
		    source    = EXCLUDED.source,
		    updated_at = NOW()
		RETURNING created_at, updated_at`
	return r.conn(ctx).QueryRow(ctx, q, c.BookID, c.FilePath, c.Source).
		Scan(&c.CreatedAt, &c.UpdatedAt)
}

func (r *coverRepo) Delete(ctx context.Context, bookID uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx, `DELETE FROM covers WHERE book_id = $1`, bookID)
	return err
}

func (r *coverRepo) MoveOnMerge(ctx context.Context, fromBookID, toBookID uuid.UUID) error {
	log := r.conn(ctx)
	const moveQ = `
		UPDATE covers SET book_id = $2
		WHERE book_id = $1
		  AND NOT EXISTS (SELECT 1 FROM covers WHERE book_id = $2)`
	if _, err := log.Exec(ctx, moveQ, fromBookID, toBookID); err != nil {
		return err
	}
	_, err := log.Exec(ctx, `DELETE FROM covers WHERE book_id = $1`, fromBookID)
	return err
}
