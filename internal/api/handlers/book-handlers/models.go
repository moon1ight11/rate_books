package bookhandlers

import "github.com/google/uuid"

type BookRequest struct {
	Title       string   `json:"title" example:"Война и мир"`
	AuthorID    string   `json:"author_id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	ReleaseDate *string  `json:"release_date" example:"1869-01-01"`
	GenreIDs    []string `json:"genre_ids" example:"7a2c3b9e-1a2b-4c3d-8e4f-0123456789ab"`
}

type MergeBooksRequest struct {
	PrimaryBookID   string `json:"primary_book_id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	DuplicateBookID string `json:"duplicate_book_id" example:"7a2c3b9e-1a2b-4c3d-8e4f-0123456789ab"`
}

type MergeBooksResponse struct {
	Message       string    `json:"message" example:"Книги объединены"`
	PrimaryBookID uuid.UUID `json:"primary_book_id"`
}
