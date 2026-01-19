package models

import (
	"github.com/google/uuid"
	"time"
)

type Book struct {
	ID          uuid.UUID
	Title       string
	AuthorID    uuid.UUID
	UserID      uuid.UUID
	Genre       string
	YearPublic  int
	YearRead    int
	Grade       int
	Description string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}
