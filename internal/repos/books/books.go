package books

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"rate_books/internal/models"
)

type BookFilter struct {
	Search          string
	AuthorID        *uuid.UUID
	GenreID         *uuid.UUID
	ScopeAll        bool
	VisibleToUserID *uuid.UUID
}

type BookRepo interface {
	Create(ctx context.Context, b *models.Book) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Book, error)
	Update(ctx context.Context, b *models.Book) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	SoftDeleteByAuthor(ctx context.Context, authorID uuid.UUID) error
	MoveToAuthor(ctx context.Context, bookID, authorID uuid.UUID) error
	List(ctx context.Context, f BookFilter, page, limit int) ([]*models.Book, int, error)

	FindByTitleAndAuthor(ctx context.Context, title string, authorID uuid.UUID) (*models.Book, error)
}

type bookRepo struct{ pool *pgxpool.Pool }

func NewBookRepo(pool *pgxpool.Pool) BookRepo { return &bookRepo{pool: pool} }
