package authors

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// удаление автора из БД
func (db *Repo) DeleteAuthor(ctx context.Context, authorID uuid.UUID) error {
	query := `
				DELETE FROM rate_books.authors
				WHERE id = $1
			`
	_, err := db.DB.ExecContext(ctx, query, authorID)
	if err != nil {
		return fmt.Errorf("error in DeleteAuthor query: %w", err)
	}

	return nil
}
