package errorsservice

import (
	"errors"
	"fmt"
	"rate_books/internal/apperr"
	"rate_books/internal/repos/db"
)

func MapDBError(err error, conflictHints map[string]string) error {
	if err == nil {
		return nil
	}
	if _, ok := apperr.AsAppError(err); ok {
		return err
	}
	if errors.Is(err, db.ErrNotFound) {
		return apperr.NotFound("Ресурс не найден")
	}
	if db.IsUniqueViolation(err) {
		cname := db.ConstraintName(err)
		if msg, ok := conflictHints[cname]; ok {
			return apperr.Conflict(msg)
		}
		return apperr.Conflict("Нарушено ограничение уникальности")
	}
	if db.IsForeignKeyViolation(err) {
		return apperr.Validation("Ссылка на несуществующую запись", nil)
	}
	if db.IsCheckViolation(err) {
		return apperr.Validation("Нарушено ограничение целостности", nil)
	}
	return apperr.Internal(fmt.Errorf("db error: %w", err))
}
