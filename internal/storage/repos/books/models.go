package books

import (
	"github.com/google/uuid"
)

type GetBookRepo struct {
	ID          uuid.UUID
	Title       string
	AuthorName  string
	UserID      uuid.UUID
	Genre       string
	YearPublic  int
	YearRead    int
	Grade       int
	Description string
}

type GetTopBook struct {
	Title       string
	AuthorName  string
	YearPublic  int
	AverageRate float64
	NumReaders  int
}
