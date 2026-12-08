package booksservice

import (
	"context"
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	"rate_books/internal/repos/books"
	errorsservice "rate_books/internal/services/errors-service"
	"rate_books/internal/services/shared"
	"rate_books/pkg/logger"

	"github.com/google/uuid"
)

func (s *BookService) Create(ctx context.Context, actorID uuid.UUID, in CreateBookInput) (*models.Book, error) {
	if in.Title == "" || len(in.Title) > 255 {
		return nil, apperr.Validation("Некорректное название",
			map[string]any{"title": "required, max 255"})
	}
	dayPrecision := "day"
	b := &models.Book{
		ID:                   uuid.New(),
		Title:                in.Title,
		AuthorID:             in.AuthorID,
		CreatedBy:            &actorID,
		ReleaseDatePrecision: &dayPrecision,
	}
	if in.ReleaseDate != nil && *in.ReleaseDate != "" {
		t, precision, err := shared.ParsePartialDate(*in.ReleaseDate)
		if err != nil {
			return nil, apperr.Validation("Некорректная дата выпуска", nil)
		}
		b.ReleaseDate = &t
		b.ReleaseDatePrecision = &precision
	}
	if err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.books.Create(ctx, b); err != nil {
			return errorsservice.MapDBError(err, nil)
		}
		return s.bookGenres.AddBatch(ctx, b.ID, in.GenreIDs)
	}); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *BookService) Get(ctx context.Context, id uuid.UUID) (*models.Book, error) {
	b, err := s.books.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return b, nil
}

func (s *BookService) Update(ctx context.Context, id uuid.UUID, in UpdateBookInput) (*models.Book, error) {
	b, err := s.books.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	if in.Title != nil {
		if *in.Title == "" || len(*in.Title) > 255 {
			return nil, apperr.Validation("Некорректное название", nil)
		}
		b.Title = *in.Title
	}
	if in.AuthorID != nil {
		b.AuthorID = *in.AuthorID
	}
	if in.ReleaseDate != nil {
		if *in.ReleaseDate == "" {
			day := "day"
			b.ReleaseDate = nil
			b.ReleaseDatePrecision = &day
		} else {
			t, precision, err := shared.ParsePartialDate(*in.ReleaseDate)
			if err != nil {
				return nil, apperr.Validation("Некорректная дата", nil)
			}
			b.ReleaseDate = &t
			b.ReleaseDatePrecision = &precision
		}
	}
	if err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.books.Update(ctx, b); err != nil {
			return errorsservice.MapDBError(err, nil)
		}
		if in.GenreIDs != nil {
			return s.bookGenres.Replace(ctx, b.ID, in.GenreIDs)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *BookService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.tx.WithTx(ctx, func(ctx context.Context) error {
		if _, err := s.books.GetByID(ctx, id); err != nil {
			return errorsservice.MapDBError(err, nil)
		}
		if err := s.books.SoftDelete(ctx, id); err != nil {
			return apperr.Internal(err)
		}
		if err := s.ub.SoftDeleteByBook(ctx, id); err != nil {
			return apperr.Internal(err)
		}
		logger.With("component", "books").Info("book soft-deleted", "book_id", id.String())
		return nil
	})
}

func (s *BookService) List(ctx context.Context, f books.BookFilter, page, limit int) ([]*models.Book, int, error) {
	page, limit = shared.NormalizePage(page, limit)
	return s.books.List(ctx, f, page, limit)
}

// Merge переносит читателей, жанры и обложку с книги-дубликата на основную
// и мягко удаляет дубликат.
func (s *BookService) Merge(ctx context.Context, in MergeBooksInput) (*MergeBooksResult, error) {
	if in.PrimaryID == in.DuplicateID {
		return nil, apperr.Validation("primary_book_id и duplicate_book_id совпадают", nil)
	}
	if err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		if _, err := s.books.GetByID(ctx, in.PrimaryID); err != nil {
			return errorsservice.MapDBError(err, nil)
		}
		if _, err := s.books.GetByID(ctx, in.DuplicateID); err != nil {
			return errorsservice.MapDBError(err, nil)
		}
		if err := s.ub.MoveWithConflictResolve(ctx, in.DuplicateID, in.PrimaryID); err != nil {
			return apperr.Internal(err)
		}
		if err := s.bookGenres.MoveWithConflictIgnore(ctx, in.DuplicateID, in.PrimaryID); err != nil {
			return apperr.Internal(err)
		}
		if err := s.covers.MoveOnMerge(ctx, in.DuplicateID, in.PrimaryID); err != nil {
			return apperr.Internal(err)
		}
		if err := s.books.SoftDelete(ctx, in.DuplicateID); err != nil {
			return apperr.Internal(err)
		}
		logger.With("component", "books").Info("books merged",
			"primary", in.PrimaryID.String(), "duplicate", in.DuplicateID.String())
		return nil
	}); err != nil {
		return nil, err
	}
	return &MergeBooksResult{PrimaryBookID: in.PrimaryID}, nil
}
