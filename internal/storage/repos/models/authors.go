package models

import (
	"time"

	"github.com/google/uuid"
)

type Author struct {
	ID          uuid.UUID `json:"author_id"`
	Surname     string    `json:"surname"`
	Name        string    `json:"name"`
	Country     string    `json:"country"`
	YearBorn    string    `json:"year_born"`
	Description string    `json:"author_description"`
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}
