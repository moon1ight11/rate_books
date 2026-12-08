package userbooksservice

import (
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	"rate_books/internal/services/shared"
	"time"
)

func (s *UserBookService) validateStatusFields(status string, rating *int, readDate *string) error {
	switch status {
	case "want_to_read":
		return nil
	case "read":
		if rating == nil || readDate == nil || *readDate == "" {
			return apperr.Validation("Для статуса read нужны rating и read_date",
				map[string]any{
					"rating":    "required for read",
					"read_date": "required for read",
				})
		}
		if *rating < 1 || *rating > 10 {
			return apperr.Validation("Оценка должна быть 1–10",
				map[string]any{"rating": "1..10"})
		}
		return nil
	default:
		return apperr.Validation("Некорректный статус",
			map[string]any{"status": "read | want_to_read"})
	}
}

func (s *UserBookService) validateConsistency(status string, rating *int, readDate *time.Time) error {
	if status == "want_to_read" && (rating != nil || readDate != nil) {
		return apperr.Validation("Для want_to_read rating и read_date должны быть null", nil)
	}
	if status == "read" && (rating == nil || readDate == nil) {
		return apperr.Validation("Для read нужны rating и read_date", nil)
	}
	return nil
}

func applyStatusFields(ub *models.UserBook, status string, rating *int, readDate *string, comment *string) {
	if status == "want_to_read" {
		ub.Rating = nil
		ub.ReadDate = nil
		ub.Comment = nil
		return
	}
	ub.Rating = rating
	if readDate != nil && *readDate != "" {
		if t, err := shared.ParseDate(*readDate); err == nil {
			ub.ReadDate = &t
		}
	}
	ub.Comment = comment
}
