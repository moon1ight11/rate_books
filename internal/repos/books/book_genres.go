package books

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookGenreRepo interface {
	AddBatch(ctx context.Context, bookID uuid.UUID, genreIDs []uuid.UUID) error
	Replace(ctx context.Context, bookID uuid.UUID, genreIDs []uuid.UUID) error
	DeleteByBook(ctx context.Context, bookID uuid.UUID) error

	MoveWithConflictIgnore(ctx context.Context, fromBookID, toBookID uuid.UUID) error
}

type bookGenreRepo struct{ pool *pgxpool.Pool }

func NewBookGenreRepo(pool *pgxpool.Pool) BookGenreRepo { return &bookGenreRepo{pool: pool} }
