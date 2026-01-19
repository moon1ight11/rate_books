package models

import (
	"github.com/google/uuid"
	"time"
)

type Author struct {
	ID          uuid.UUID
	Surname     string
	Name        string
	Country     string
	YearBorn    string
	Description string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}
