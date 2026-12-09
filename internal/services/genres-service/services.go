package genresservice

import (
	"context"
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	errorsservice "rate_books/internal/services/errors-service"

	"github.com/google/uuid"
)

func (s *GenreService) List(ctx context.Context) ([]*models.Genre, error) {
	return s.genres.List(ctx)
}

func (s *GenreService) Create(ctx context.Context, name string) (*models.Genre, error) {
	if name == "" || len(name) > 100 {
		return nil, apperr.Validation("Некорректное название жанра",
			map[string]any{"name": "required, max 100"})
	}
	g := &models.Genre{ID: uuid.New(), Name: name}
	if err := s.genres.Create(ctx, g); err != nil {
		return nil, errorsservice.MapDBError(err, map[string]string{
			"genres_name_key": "Жанр с таким названием уже существует",
		})
	}
	return g, nil
}

func (s *GenreService) Update(ctx context.Context, id uuid.UUID, name string) (*models.Genre, error) {
	if name == "" || len(name) > 100 {
		return nil, apperr.Validation("Некорректное название жанра", nil)
	}
	g, err := s.genres.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	g.Name = name
	if err := s.genres.Update(ctx, g); err != nil {
		return nil, errorsservice.MapDBError(err, map[string]string{
			"genres_name_key": "Жанр с таким названием уже существует",
		})
	}
	return g, nil
}

func (s *GenreService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.genres.GetByID(ctx, id); err != nil {
		return errorsservice.MapDBError(err, nil)
	}
	return errorsservice.MapDBError(s.genres.Delete(ctx, id), nil)
}
