package userbooksservice

import (
	"context"
	"errors"
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	"rate_books/internal/repos/db"
	"rate_books/internal/repos/stats"
	"rate_books/internal/repos/users"
	errorsservice "rate_books/internal/services/errors-service"
	"rate_books/internal/services/shared"
	"rate_books/pkg/logger"

	"github.com/google/uuid"
)

func (s *UserBookService) Add(ctx context.Context, userID uuid.UUID, in AddMyBookInput) (*models.UserBook, error) {
	variants := 0
	if in.BookID != nil {
		variants++
	}
	if in.NewBook != nil {
		variants++
	}
	if variants != 1 {
		return nil, apperr.Validation("Нужно указать ровно один вариант: book_id или new_book", nil)
	}
	if err := s.validateStatusFields(in.Status, in.Rating, in.ReadDate); err != nil {
		return nil, err
	}

	var created *models.UserBook

	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		var bookID uuid.UUID

		switch {
		case in.BookID != nil:
			b, err := s.books.GetByID(ctx, *in.BookID)
			if err != nil {
				return errorsservice.MapDBError(err, nil)
			}
			bookID = b.ID

		case in.NewBook != nil:
			// определить автора
			var authorID uuid.UUID
			if in.NewBook.AuthorID != nil {
				if _, err := s.authors.GetByID(ctx, *in.NewBook.AuthorID); err != nil {
					return errorsservice.MapDBError(err, nil)
				}
				authorID = *in.NewBook.AuthorID
			} else if in.NewBook.NewAuthor != nil {
				a := &models.Author{
					ID:         uuid.New(),
					FirstName:  in.NewBook.NewAuthor.FirstName,
					LastName:   in.NewBook.NewAuthor.LastName,
					MiddleName: in.NewBook.NewAuthor.MiddleName,
					Country:    in.NewBook.NewAuthor.Country,
					Bio:        in.NewBook.NewAuthor.Bio,
					CreatedBy:  &userID,
				}
				if in.NewBook.NewAuthor.BirthDate != nil && *in.NewBook.NewAuthor.BirthDate != "" {
					t, err := shared.ParseDate(*in.NewBook.NewAuthor.BirthDate)
					if err != nil {
						return apperr.Validation("Некорректная дата рождения автора", nil)
					}
					a.BirthDate = &t
				}
				if err := s.authors.Create(ctx, a); err != nil {
					return errorsservice.MapDBError(err, nil)
				}
				authorID = a.ID
			} else {
				return apperr.Validation("Нужно указать author_id или new_author", nil)
			}

			dayPrecision := "day"
			b := &models.Book{
				ID:                   uuid.New(),
				Title:                in.NewBook.Title,
				AuthorID:             authorID,
				CreatedBy:            &userID,
				ReleaseDatePrecision: &dayPrecision,
			}
			if in.NewBook.ReleaseDate != nil && *in.NewBook.ReleaseDate != "" {
				t, precision, err := shared.ParsePartialDate(*in.NewBook.ReleaseDate)
				if err != nil {
					return apperr.Validation("Некорректная дата выпуска", nil)
				}
				b.ReleaseDate = &t
				b.ReleaseDatePrecision = &precision
			}
			if err := s.books.Create(ctx, b); err != nil {
				return errorsservice.MapDBError(err, nil)
			}
			if err := s.bookGenres.AddBatch(ctx, b.ID, in.NewBook.GenreIDs); err != nil {
				return apperr.Internal(err)
			}
			bookID = b.ID
		}

		// user_books: если запись уже есть (включая мягко удалённую) — обновляем статус и поля
		ub := &models.UserBook{
			UserID: userID,
			BookID: bookID,
			Status: in.Status,
		}
		applyStatusFields(ub, in.Status, in.Rating, in.ReadDate, in.Comment)

		existing, err := s.ub.GetByUserAndBook(ctx, userID, bookID)
		switch {
		case err == nil:
			existing.Status = ub.Status
			existing.Rating = ub.Rating
			existing.ReadDate = ub.ReadDate
			existing.ReadDatePrecision = ub.ReadDatePrecision
			existing.Comment = ub.Comment
			if err := s.ub.Update(ctx, existing); err != nil {
				return errorsservice.MapDBError(err, nil)
			}
			created = existing
		case errors.Is(err, db.ErrNotFound):
			ub.ID = uuid.New()
			if err := s.ub.Create(ctx, ub); err != nil {
				return errorsservice.MapDBError(err, map[string]string{
					"user_books_user_id_book_id_key": "Книга уже в вашей библиотеке",
				})
			}
			created = ub
		default:
			return errorsservice.MapDBError(err, nil)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// enqueue воркер обложек (best-effort)
	if in.NewBook != nil && s.coverQueue != nil {
		b, _ := s.books.GetByID(ctx, created.BookID)
		if b != nil && b.Author != nil {
			s.coverQueue.EnqueueBook(b.ID, b.Title, b.Author.LastName)
		}
	}

	// перечитать с вложенными данными
	full, err := s.ub.GetByID(ctx, created.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	logger.With("component", "user_books").Info("book added to library",
		"user_id", userID.String(), "user_book_id", full.ID.String())
	return full, nil
}

func (s *UserBookService) Update(ctx context.Context, userID, id uuid.UUID, in UpdateMyBookInput) (*models.UserBook, error) {
	ub, err := s.ub.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	if ub.UserID != userID {
		return nil, apperr.NotFound("Запись не найдена")
	}

	if in.Status != nil {
		ub.Status = *in.Status
	}
	if in.ClearRating {
		ub.Rating = nil
	} else if in.Rating != nil {
		ub.Rating = in.Rating
	}
	if in.ClearReadDate {
		ub.ReadDate = nil
		ub.ReadDatePrecision = nil
	} else if in.ReadDate != nil {
		if *in.ReadDate == "" {
			ub.ReadDate = nil
			ub.ReadDatePrecision = nil
		} else {
			t, precision, err := shared.ParsePartialDate(*in.ReadDate)
			if err != nil {
				return nil, apperr.Validation("Некорректная дата прочтения", nil)
			}
			ub.ReadDate = &t
			ub.ReadDatePrecision = &precision
		}
	}
	if in.ClearComment {
		ub.Comment = nil
	} else if in.Comment != nil {
		if len(*in.Comment) > 10000 {
			return nil, apperr.Validation("Комментарий слишком длинный",
				map[string]any{"comment": "max 10000"})
		}
		ub.Comment = in.Comment
	}

	if err := s.validateConsistency(ub.Status, ub.Rating, ub.ReadDate); err != nil {
		return nil, err
	}

	if err := s.ub.Update(ctx, ub); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return s.ub.GetByID(ctx, id)
}

func (s *UserBookService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	ub, err := s.ub.GetByID(ctx, id)
	if err != nil {
		return errorsservice.MapDBError(err, nil)
	}
	if ub.UserID != userID {
		return apperr.NotFound("Запись не найдена")
	}
	if err := s.ub.SoftDelete(ctx, id); err != nil {
		return apperr.Internal(err)
	}
	logger.With("component", "user_books").Info("user_book deleted",
		"user_id", userID.String(), "user_book_id", id.String())
	return nil
}

func (s *UserBookService) Get(ctx context.Context, userID, id uuid.UUID) (*models.UserBook, error) {
	ub, err := s.ub.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	if ub.UserID != userID {
		return nil, apperr.NotFound("Запись не найдена")
	}
	return ub, nil
}

func (s *UserBookService) List(ctx context.Context, f users.MyBooksFilter, page, limit int) ([]*models.UserBook, int, error) {
	page, limit = shared.NormalizePage(page, limit)
	return s.ub.List(ctx, f, page, limit)
}

func (s *UserBookService) Stats(ctx context.Context, userID uuid.UUID) (*stats.MyStats, error) {
	return s.stats.GetMyStats(ctx, userID)
}
