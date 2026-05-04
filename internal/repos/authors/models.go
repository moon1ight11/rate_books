package authors

import (
	"github.com/google/uuid"
)

type GetAuthorRepo struct {
	ID          uuid.UUID
	Surname     string
	Name        string
	Country     string
	YearBorn    int
	Description string
}

type GetTopAuthor struct {
	Id           uuid.UUID
	Surname      string
	Name         string
	Country      string
	YearBorn     int
	SummaryBooks int
}
