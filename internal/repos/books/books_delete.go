package books

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// удаление книги из БД
func (db *Repo) DeleteBook(ctx context.Context, bookID uuid.UUID) error {
	query := `
				DELETE FROM rate_books.books
				WHERE id = $1
			`
	_, err := db.DataBase.DB.ExecContext(ctx, query, bookID)
	if err != nil {
		return fmt.Errorf("error in DeleteBook query: %w", err)
	}

	return nil
}
