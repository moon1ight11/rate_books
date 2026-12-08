package authorsservice

import (
	"context"
	"errors"
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	"rate_books/internal/repos/db"
	errorsservice "rate_books/internal/services/errors-service"
	"rate_books/internal/services/shared"
	"rate_books/pkg/logger"

	"github.com/google/uuid"
)

func (s *AuthorService) Create(ctx context.Context, actorID uuid.UUID, in CreateAuthorInput) (*models.Author, error) {
	if in.FirstName == "" || in.LastName == "" {
		return nil, apperr.Validation("Имя и фамилия обязательны", nil)
	}
	a := &models.Author{
		ID:         uuid.New(),
		FirstName:  in.FirstName,
		LastName:   in.LastName,
		MiddleName: in.MiddleName,
		Country:    in.Country,
		Bio:        in.Bio,
		CreatedBy:  &actorID,
	}
	if in.BirthDate != nil && *in.BirthDate != "" {
		t, precision, err := shared.ParsePartialDate(*in.BirthDate)
		if err != nil {
			return nil, apperr.Validation("Некорректная дата",
				map[string]any{"birth_date": "YYYY | YYYY-MM | YYYY-MM-DD"})
		}
		a.BirthDate = &t
		a.BirthDatePrecision = &precision
	}
	if err := s.authors.Create(ctx, a); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return a, nil
}

func (s *AuthorService) Get(ctx context.Context, id uuid.UUID) (*models.Author, error) {
	a, err := s.authors.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return a, nil
}

func (s *AuthorService) List(ctx context.Context, search string, page, limit int) ([]*models.Author, int, error) {
	page, limit = shared.NormalizePage(page, limit)
	return s.authors.List(ctx, search, page, limit)
}

func (s *AuthorService) ListBooks(ctx context.Context, id uuid.UUID, page, limit int) ([]*models.Book, int, error) {
	if _, err := s.authors.GetByID(ctx, id); err != nil {
		return nil, 0, errorsservice.MapDBError(err, nil)
	}
	page, limit = shared.NormalizePage(page, limit)
	return s.authors.ListBooks(ctx, id, page, limit)
}

func (s *AuthorService) Update(ctx context.Context, id uuid.UUID, in CreateAuthorInput) (*models.Author, error) {
	a, err := s.authors.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	if in.FirstName != "" {
		a.FirstName = in.FirstName
	}
	if in.LastName != "" {
		a.LastName = in.LastName
	}
	a.MiddleName = in.MiddleName
	a.Country = in.Country
	a.Bio = in.Bio
	if in.BirthDate != nil {
		if *in.BirthDate == "" {
			a.BirthDate = nil
			a.BirthDatePrecision = nil
		} else {
			t, precision, err := shared.ParsePartialDate(*in.BirthDate)
			if err != nil {
				return nil, apperr.Validation("Некорректная дата", nil)
			}
			a.BirthDate = &t
			a.BirthDatePrecision = &precision
		}
	}
	if err := s.authors.Update(ctx, a); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return a, nil
}

// Delete — soft delete автора + каскад на книги и user_books.
func (s *AuthorService) Delete(ctx context.Context, id uuid.UUID) error {
	a, err := s.authors.GetByID(ctx, id)
	if err != nil {
		return errorsservice.MapDBError(err, nil)
	}
	if err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.authors.SoftDelete(ctx, id); err != nil {
			return apperr.Internal(err)
		}
		if err := s.books.SoftDeleteByAuthor(ctx, id); err != nil {
			return apperr.Internal(err)
		}
		if err := s.ub.SoftDeleteByAuthor(ctx, id); err != nil {
			return apperr.Internal(err)
		}
		logger.With("component", "authors").Info("author soft-deleted",
			"author_id", id.String())
		return nil
	}); err != nil {
		return err
	}
	s.removePhotoFile(a.PhotoPath)
	return nil
}

func (s *AuthorService) Merge(ctx context.Context, in MergeInput) (*MergeResult, error) {
	if in.PrimaryID == in.DuplicateID {
		return nil, apperr.Validation("primary_author_id и duplicate_author_id совпадают", nil)
	}
	res := &MergeResult{PrimaryAuthorID: in.PrimaryID}

	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		if _, err := s.authors.GetByID(ctx, in.PrimaryID); err != nil {
			return errorsservice.MapDBError(err, nil)
		}
		if _, err := s.authors.GetByID(ctx, in.DuplicateID); err != nil {
			return errorsservice.MapDBError(err, nil)
		}

		dupBooks, _, err := s.authors.ListBooks(ctx, in.DuplicateID, 1, 1000)
		if err != nil {
			return apperr.Internal(err)
		}

		for _, dupBook := range dupBooks {
			// есть ли у primary уже книга с тем же title?
			existing, err := s.books.FindByTitleAndAuthor(ctx, dupBook.Title, in.PrimaryID)
			if err != nil && !errors.Is(err, db.ErrNotFound) {
				return apperr.Internal(err)
			}
			if err == nil && existing != nil {
				// merge книг
				if err := s.ub.MoveWithConflictResolve(ctx, dupBook.ID, existing.ID); err != nil {
					return apperr.Internal(err)
				}
				if err := s.bookGenres.MoveWithConflictIgnore(ctx, dupBook.ID, existing.ID); err != nil {
					return apperr.Internal(err)
				}
				// обложка: если у основной нет — переносим; иначе удалим запись дубликата
				if err := s.covers.MoveOnMerge(ctx, dupBook.ID, existing.ID); err != nil {
					return apperr.Internal(err)
				}
				// пометить книгу-дубликат deleted
				if err := s.books.SoftDelete(ctx, dupBook.ID); err != nil {
					return apperr.Internal(err)
				}
				res.BooksMerged++
			} else {
				// просто переносим автора
				if err := s.books.MoveToAuthor(ctx, dupBook.ID, in.PrimaryID); err != nil {
					return apperr.Internal(err)
				}
				res.BooksMoved++
			}
		}

		if err := s.authors.SoftDelete(ctx, in.DuplicateID); err != nil {
			return apperr.Internal(err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	logger.With("component", "authors").Info("authors merged",
		"primary", in.PrimaryID.String(),
		"duplicate", in.DuplicateID.String(),
		"books_moved", res.BooksMoved,
		"books_merged", res.BooksMerged)
	return res, nil
}
