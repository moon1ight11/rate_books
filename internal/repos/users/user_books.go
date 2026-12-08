package users

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"rate_books/internal/models"
)

type MyBooksFilter struct {
	UserID          uuid.UUID
	BookID          *uuid.UUID
	Status          string
	GenreIDs        []uuid.UUID
	AuthorID        *uuid.UUID
	ReadDateFrom    *string // YYYY-MM-DD
	ReadDateTo      *string
	ReleaseDateFrom *string
	ReleaseDateTo   *string
	RatingFrom      *int
	RatingTo        *int
	Search          string
	Sort            string
}

type UserBookRepo interface {
	Create(ctx context.Context, ub *models.UserBook) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.UserBook, error)
	Update(ctx context.Context, ub *models.UserBook) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, f MyBooksFilter, page, limit int) ([]*models.UserBook, int, error)
	GetByUserAndBook(ctx context.Context, userID, bookID uuid.UUID) (*models.UserBook, error)

	SoftDeleteByBook(ctx context.Context, bookID uuid.UUID) error
	SoftDeleteByAuthor(ctx context.Context, authorID uuid.UUID) error
	MoveWithConflictResolve(ctx context.Context, fromBookID, toBookID uuid.UUID) error
}

type userBookRepo struct{ pool *pgxpool.Pool }

func NewUserBookRepo(pool *pgxpool.Pool) UserBookRepo { return &userBookRepo{pool: pool} }
