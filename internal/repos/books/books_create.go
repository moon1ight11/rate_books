package books

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// добавление книги в БД
func (db *Repo) CreateBook(
	ctx context.Context, 
	title string,
	authorID uuid.UUID,
	genre string,
	userID uuid.UUID,
	yearPublic int,
	yearRead int,
	grade int,
	description string,
) (uuid.UUID, error) {
	var bookID uuid.UUID

	query := `
				INSERT INTO rate_books.books (title, author_id, genre, user_id, year_public, year_read, grade, description)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
				RETURNING id
			`

	err := db.DataBase.DB.QueryRowContext(
		ctx,
		query,
		title,
		authorID,
		genre,
		userID,
		yearPublic,
		yearRead,
		grade,
		description,
	).Scan(&bookID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("Error in CreateBook query: %w", err)
	}

	return bookID, nil
}
