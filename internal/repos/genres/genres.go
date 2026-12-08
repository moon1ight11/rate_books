package genres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"rate_books/internal/models"
)

type GenreRepo interface {
	Create(ctx context.Context, g *models.Genre) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Genre, error)
	Update(ctx context.Context, g *models.Genre) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]*models.Genre, error)
}

type genreRepo struct{ pool *pgxpool.Pool }

func NewGenreRepo(pool *pgxpool.Pool) GenreRepo { return &genreRepo{pool: pool} }
