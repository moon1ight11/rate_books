package covers

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"rate_books/internal/models"
)

type CoverRepo interface {
	Get(ctx context.Context, bookID uuid.UUID) (*models.Cover, error)
	Upsert(ctx context.Context, c *models.Cover) error
	Delete(ctx context.Context, bookID uuid.UUID) error

	// MoveOnMerge переносит обложку fromBookID на toBookID, если у последней её нет,
	// и удаляет запись обложки дубликата.
	MoveOnMerge(ctx context.Context, fromBookID, toBookID uuid.UUID) error

	ReplaceCandidates(ctx context.Context, bookID uuid.UUID, candidates []models.CoverCandidate) error
	ListCandidates(ctx context.Context, bookID uuid.UUID) ([]models.CoverCandidate, error)
}

type coverRepo struct{ pool *pgxpool.Pool }

func NewCoverRepo(pool *pgxpool.Pool) CoverRepo { return &coverRepo{pool: pool} }
