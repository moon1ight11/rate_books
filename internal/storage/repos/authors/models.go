package authors

import (
	"github.com/google/uuid"
)

type GetAuthor struct {
	ID          uuid.UUID `json:"author_id"`
	Surname     string    `json:"surname"`
	Name        string    `json:"name"`
	Country     string    `json:"country"`
	YearBorn    string    `json:"year_born"`
	Description string    `json:"author_description"`
}
