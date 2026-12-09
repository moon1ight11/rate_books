package authorsservice

import (
	"context"
	"os"
	"path/filepath"

	"rate_books/internal/apperr"
	"rate_books/internal/models"
	errorsservice "rate_books/internal/services/errors-service"

	"github.com/google/uuid"
)

func (s *AuthorService) UploadPhoto(ctx context.Context, id uuid.UUID, jpegBytes []byte) (*models.Author, error) {
	if _, err := s.authors.GetByID(ctx, id); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	if len(jpegBytes) == 0 || len(jpegBytes) > 5*1024*1024 {
		return nil, apperr.Validation("Некорректный размер файла", nil)
	}
	if err := os.MkdirAll(s.photoDir, 0o755); err != nil {
		return nil, apperr.Internal(err)
	}
	fname := id.String() + ".jpg"
	if err := os.WriteFile(filepath.Join(s.photoDir, fname), jpegBytes, 0o644); err != nil {
		return nil, apperr.Internal(err)
	}
	path := "/uploads/authors/" + fname
	if err := s.authors.UpdatePhoto(ctx, id, &path); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return s.authors.GetByID(ctx, id)
}

func (s *AuthorService) DeletePhoto(ctx context.Context, id uuid.UUID) (*models.Author, error) {
	a, err := s.authors.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	s.removePhotoFile(a.PhotoPath)
	if err := s.authors.UpdatePhoto(ctx, id, nil); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return s.authors.GetByID(ctx, id)
}

func (s *AuthorService) removePhotoFile(path *string) {
	if path == nil || *path == "" {
		return
	}
	_ = os.Remove(filepath.Join(s.photoDir, filepath.Base(*path)))
}
