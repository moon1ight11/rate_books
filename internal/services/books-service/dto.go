package booksservice

import "github.com/google/uuid"

type CreateBookInput struct {
	Title       string
	AuthorID    uuid.UUID
	ReleaseDate *string
	GenreIDs    []uuid.UUID
}

type UpdateBookInput struct {
	Title       *string
	AuthorID    *uuid.UUID
	ReleaseDate *string
	GenreIDs    []uuid.UUID
}
