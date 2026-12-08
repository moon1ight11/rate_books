package booksservice

import (
	"context"
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	"rate_books/internal/repos/books"
	"rate_books/internal/repos/users"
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
	b := &models.Book{
		ID:        uuid.New(),
		Title:     in.Title,
		AuthorID:  in.AuthorID,
		CreatedBy: &actorID,
	}
	if in.ReleaseDate != nil && *in.ReleaseDate != "" {
		t, err := shared.ParseDate(*in.ReleaseDate)
		if err != nil {
			return nil, apperr.Validation("Некорректная дата выпуска", nil)
		}
		b.ReleaseDate = &t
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

func (s *BookService) Get(ctx context.Context, id uuid.UUID, userID uuid.UUID, isAdmin bool) (*models.Book, error) {
	b, err := s.books.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	if !isAdmin {
		if !s.userHasBook(ctx, userID, id) {
			return nil, apperr.NotFound("Книга не найдена")
		}
	}
	return b, nil
}

func (s *BookService) userHasBook(ctx context.Context, userID, bookID uuid.UUID) bool {
	_, total, err := s.ub.List(ctx, users.MyBooksFilter{
		UserID: userID,
		BookID: &bookID,
	}, 1, 1)
	return err == nil && total > 0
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
			b.ReleaseDate = nil
		} else {
			t, err := shared.ParseDate(*in.ReleaseDate)
			if err != nil {
				return nil, apperr.Validation("Некорректная дата", nil)
			}
			b.ReleaseDate = &t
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
