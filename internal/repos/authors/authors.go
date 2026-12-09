package authors

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"rate_books/internal/models"
)

type AuthorRepo interface {
	Create(ctx context.Context, a *models.Author) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Author, error)
	Update(ctx context.Context, a *models.Author) error
	UpdatePhoto(ctx context.Context, id uuid.UUID, path *string) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, search string, page, limit int) ([]*models.Author, int, error)
	ListBooks(ctx context.Context, authorID uuid.UUID, page, limit int) ([]*models.Book, int, error)
}

type authorRepo struct {
	pool *pgxpool.Pool
}

func NewAuthorRepo(pool *pgxpool.Pool) AuthorRepo {
	return &authorRepo{pool: pool}
}
