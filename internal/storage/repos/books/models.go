package books

import (
	"github.com/google/uuid"
)

type GetBook struct {
	ID          uuid.UUID `json:"book_id"`
	Title       string    `json:"title"`
	AuthorID    uuid.UUID `json:"author_id"`
	UserID      uuid.UUID
	Genre       string `json:"genre"`
	YearPublic  int    `json:"year_public"`
	YearRead    int    `json:"year_read"`
	Grade       int    `json:"grade"`
	Description string `json:"book_description"`
}
