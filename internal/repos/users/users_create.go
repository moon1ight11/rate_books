package users

import (
	"fmt"
	"github.com/google/uuid"
)

// добавление пользователя в БД
func (db *Repo) CreateUser(
	name string,
	password string,
	email string,
	role string,
) (uuid.UUID, error) {
	query := `
				INSERT INTO rate_books.users (name, password, email, role)
				VALUES ($1, $2, $3, $4)
				RETURNING id
			`

	var userID uuid.UUID

	err := db.DB.QueryRow(query, name, password, email, role).Scan(&userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("error in CreateUser query: %w", err)
	}

	return userID, nil
}
