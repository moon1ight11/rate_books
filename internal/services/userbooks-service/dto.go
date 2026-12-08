package userbooksservice

import (
	authorsservice "rate_books/internal/services/authors-service"

	"github.com/google/uuid"
)

type AddMyBookInput struct {
	// Вариант A
	BookID *uuid.UUID
	// Вариант B/C
	NewBook *NewBookInput

	Status   string
	Rating   *int
	ReadDate *string
	Comment  *string
}

type NewBookInput struct {
	Title       string
	AuthorID    *uuid.UUID
	NewAuthor   *authorsservice.CreateAuthorInput
	ReleaseDate *string
	GenreIDs    []uuid.UUID
}

type UpdateMyBookInput struct {
	Status        *string
	Rating        *int
	ReadDate      *string
	Comment       *string
	ClearRating   bool
	ClearReadDate bool
	ClearComment  bool
}
