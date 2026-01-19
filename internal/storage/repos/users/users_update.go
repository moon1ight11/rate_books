package users

import (
	"database/sql"
	"fmt"
	"github.com/google/uuid"
)

// обновление имени пользователя
func (db *Repo) UpdateUserName(name string, userID uuid.UUID, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.users
				SET name = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.Exec(query, name, userID)
	if err != nil {
		return fmt.Errorf("error in UpdateUserName query: %w", err)
	}

	return nil
}

// обновление email пользователя
func (db *Repo) UpdateUserEmail(email string, userID uuid.UUID, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.users
				SET email = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.Exec(query, email, userID)
	if err != nil {
		return fmt.Errorf("error in UpdateUserEmail query: %w", err)
	}

	return nil
}

// обновление пароля пользователя
func (db *Repo) UpdateUserPassword(password string, userID uuid.UUID, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.users
				SET password = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.Exec(query, password, userID)
	if err != nil {
		return fmt.Errorf("error in UpdateUserPassword query: %w", err)
	}

	return nil
}
