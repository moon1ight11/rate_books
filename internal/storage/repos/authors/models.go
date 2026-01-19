package authors

import (
	"github.com/google/uuid"
)

type GetAuthorRepo struct {
	ID          uuid.UUID `json:"author_id"`
	Surname     string    `json:"surname"`
	Name        string    `json:"name"`
	Country     string    `json:"country"`
	YearBorn    int       `json:"year_born"`
	Description string    `json:"author_description"`
}

type GetTopAuthor struct {
	Surname      string
	Name         string
	Country      string
	YearBorn     int
	SummaryBooks int
}
