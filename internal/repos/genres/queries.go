package genres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"rate_books/internal/models"
	"rate_books/internal/repos/db"
)

func (r *genreRepo) conn(ctx context.Context) db.Querier {
	return db.Conn(ctx, r.pool)
}

func (r *genreRepo) Create(ctx context.Context, g *models.Genre) error {
	const q = `INSERT INTO genres (id, name) VALUES ($1, $2)
	           RETURNING created_at, updated_at`
	return r.conn(ctx).QueryRow(ctx, q, g.ID, g.Name).Scan(&g.CreatedAt, &g.UpdatedAt)
}

func (r *genreRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Genre, error) {
	const q = `SELECT id, name, created_at, updated_at FROM genres WHERE id = $1`
	var g models.Genre
	err := r.conn(ctx).QueryRow(ctx, q, id).Scan(&g.ID, &g.Name, &g.CreatedAt, &g.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, db.ErrNotFound
	}
	return &g, err
}

func (r *genreRepo) Update(ctx context.Context, g *models.Genre) error {
	const q = `UPDATE genres SET name = $2 WHERE id = $1 RETURNING updated_at`
	return r.conn(ctx).QueryRow(ctx, q, g.ID, g.Name).Scan(&g.UpdatedAt)
}

func (r *genreRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.conn(ctx).Exec(ctx, `DELETE FROM genres WHERE id = $1`, id)
	return err
}

func (r *genreRepo) List(ctx context.Context) ([]*models.Genre, error) {
	const q = `
		SELECT g.id, g.name, g.created_at, g.updated_at,
		       COUNT(DISTINCT bg.book_id) FILTER (WHERE b.deleted_at IS NULL) AS books_count
		FROM genres g
		LEFT JOIN book_genres bg ON bg.genre_id = g.id
		LEFT JOIN books b       ON b.id = bg.book_id
		GROUP BY g.id
		ORDER BY g.name ASC`
	rows, err := r.conn(ctx).Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*models.Genre
	for rows.Next() {
		var g models.Genre
		if err := rows.Scan(&g.ID, &g.Name, &g.CreatedAt, &g.UpdatedAt, &g.BooksCount); err != nil {
			return nil, err
		}
		out = append(out, &g)
	}
	return out, rows.Err()
}
