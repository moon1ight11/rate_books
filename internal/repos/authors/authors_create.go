package authors

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// добавление автора в БД
func (db *Repo) CreateAuthor(
	ctx context.Context,
	surname string,
	name string,
	country string,
	yearBorn int,
	description string,
) (uuid.UUID, error) {
	var authorID uuid.UUID

	query := `
				INSERT INTO rate_books.authors (surname, name, country, year_born, description)
				VALUES ($1, $2, $3, $4, $5)
				RETURNING id
			`
	err := db.DataBase.DB.QueryRowContext(
		ctx,
		query,
		surname,
		name,
		country,
		yearBorn,
		description,
	).Scan(&authorID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("Error in CreateAuthor query: %w", err)
	}

	return authorID, nil
}
