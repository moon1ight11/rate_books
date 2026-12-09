package mybookshandlers

import (
	authorhandlers "rate_books/internal/api/handlers/author-handlers"
)

type AddMyBookRequest struct {
	BookID   *string         `json:"book_id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	NewBook  *NewBookRequest `json:"new_book"`
	Status   string          `json:"status" example:"read"`
	Rating   *int            `json:"rating" example:"5"`
	ReadDate *string         `json:"read_date" example:"2024-01-01"`
	Comment  *string         `json:"comment" example:"Отличная книга"`
}

type NewBookRequest struct {
	Title       string                        `json:"title" example:"Новая книга"`
	AuthorID    *string                       `json:"author_id" example:"7a2c3b9e-1a2b-4c3d-8e4f-0123456789ab"`
	NewAuthor   *authorhandlers.AuthorRequest `json:"new_author"`
	ReleaseDate *string                       `json:"release_date" example:"2020-01-01"`
	GenreIDs    []string                      `json:"genre_ids" example:"8b3c4b9e-1a2b-4c3d-8e4f-0123456789ab"`
}

type UpdateMyBookRequest struct {
	Status        *string `json:"status" example:"read"`
	Rating        *int    `json:"rating" example:"4"`
	ReadDate      *string `json:"read_date" example:"2024-05-01"`
	Comment       *string `json:"comment" example:"Перечитал"`
	ClearRating   bool    `json:"clear_rating" example:"false"`
	ClearReadDate bool    `json:"clear_read_date" example:"false"`
	ClearComment  bool    `json:"clear_comment" example:"false"`
}
