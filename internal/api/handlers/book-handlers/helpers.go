package bookhandlers

import (
	"rate_books/internal/apperr"

	"github.com/google/uuid"
)

func ParseGenreIDs(ids []string) ([]uuid.UUID, error) {
	out := make([]uuid.UUID, 0, len(ids))
	for _, s := range ids {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, apperr.Validation("Некорректный genre_id", nil)
		}
		out = append(out, id)
	}
	return out, nil
}
