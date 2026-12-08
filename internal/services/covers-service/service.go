package coversservice

import (
	"context"
	"os"
	"path/filepath"
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	errorsservice "rate_books/internal/services/errors-service"

	"github.com/google/uuid"
)

func (s *CoverService) Get(ctx context.Context, bookID uuid.UUID) (*models.Cover, error) {
	c, err := s.covers.Get(ctx, bookID)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return c, nil
}

func (s *CoverService) Upload(ctx context.Context, bookID uuid.UUID, jpegBytes []byte) (*models.Cover, error) {
	if _, err := s.books.GetByID(ctx, bookID); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	if len(jpegBytes) == 0 || len(jpegBytes) > 5*1024*1024 {
		return nil, apperr.Validation("Некорректный размер файла", nil)
	}

	fname := bookID.String() + ".jpg"
	full := filepath.Join(s.uploadDir, fname)

	if err := os.MkdirAll(s.uploadDir, 0o755); err != nil {
		return nil, apperr.Internal(err)
	}

	// удалить старый файл, если есть
	if old, err := s.covers.Get(ctx, bookID); err == nil && old.Source == "manual" {
		if old.FilePath != "" {
			_ = os.Remove(filepath.Join(s.uploadDir, filepath.Base(old.FilePath)))
		}
	}

	if err := os.WriteFile(full, jpegBytes, 0o644); err != nil {
		return nil, apperr.Internal(err)
	}

	c := &models.Cover{
		BookID:   bookID,
		FilePath: "/uploads/covers/" + fname,
		Source:   "manual",
	}
	if err := s.covers.Upsert(ctx, c); err != nil {
		return nil, apperr.Internal(err)
	}
	return c, nil
}

func (s *CoverService) Delete(ctx context.Context, bookID uuid.UUID) error {
	c, err := s.covers.Get(ctx, bookID)
	if err != nil {
		return errorsservice.MapDBError(err, nil)
	}
	if c.Source == "manual" && c.FilePath != "" {
		_ = os.Remove(filepath.Join(s.uploadDir, filepath.Base(c.FilePath)))
	}
	return errorsservice.MapDBError(s.covers.Delete(ctx, bookID), nil)
}

func (s *CoverService) SaveWorkerResult(ctx context.Context, bookID uuid.UUID, jpegBytes []byte, source string) error {
	fname := bookID.String() + ".jpg"
	full := filepath.Join(s.uploadDir, fname)
	if err := os.MkdirAll(s.uploadDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(full, jpegBytes, 0o644); err != nil {
		return err
	}
	return s.covers.Upsert(ctx, &models.Cover{
		BookID:   bookID,
		FilePath: "/uploads/covers/" + fname,
		Source:   source,
	})
}

func (s *CoverService) ListCandidates(ctx context.Context, bookID uuid.UUID) ([]models.CoverCandidate, error) {
	if _, err := s.books.GetByID(ctx, bookID); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	cands, err := s.covers.ListCandidates(ctx, bookID)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return cands, nil
}

func (s *CoverService) SelectCandidate(ctx context.Context, bookID uuid.UUID, idx int) (*models.Cover, error) {
	if _, err := s.books.GetByID(ctx, bookID); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	cands, err := s.covers.ListCandidates(ctx, bookID)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	var chosen *models.CoverCandidate
	for i := range cands {
		if cands[i].Idx == idx {
			chosen = &cands[i]
			break
		}
	}
	if chosen == nil {
		return nil, apperr.NotFound("Вариант обложки не найден")
	}
	c := &models.Cover{BookID: bookID, FilePath: chosen.FilePath, Source: chosen.Source}
	if err := s.covers.Upsert(ctx, c); err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return c, nil
}
