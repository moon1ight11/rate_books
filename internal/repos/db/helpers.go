package db

import (
	"errors"
	"fmt"
	"rate_books/internal/models"

	"github.com/jackc/pgx/v5"
)

func ArgIdx(n int) string { return fmt.Sprintf("$%d", n) }

type RowScanner interface {
	Scan(dest ...any) error
}

func ScanUser(row RowScanner) (*models.User, error) {
	var u models.User
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash,
		&u.BirthDate, &u.IsAdmin, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
