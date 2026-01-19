package models

import (
	"github.com/google/uuid"
)

type GetTopBook struct {
	Title       string  `json:"title"`
	AuthorName  string  `json:"author_name"`
	YearPublic  int     `json:"year_public"`
	AverageRate float64 `json:"average_rate"`
	NumReaders  int     `json:"num_readers"`
}

type BookCreate struct {
	Title       string    `json:"title"`
	Author_id   uuid.UUID `json:"author_id"`
	Genre       string    `json:"genre"`
	YearPublic  int       `json:"year_public"`
	YearRead    int       `json:"year_read"`
	Grade       int       `json:"grade"`
	Description string    `json:"description"`
}

type GetBooks struct {
	Title       string `json:"title"`
	AuthorName  string `json:"author_name"`
	Genre       string `json:"genre"`
	YearPublic  int    `json:"year_public"`
	YearRead    int    `json:"year_read"`
	Grade       int    `json:"grade"`
	Description string `json:"description"`
}

type UpdateBook struct {
	Id          uuid.UUID  `json:"book_id"`
	UserId      uuid.UUID  `json:"user_id"`
	AuthorId    *uuid.UUID `json:"author_id"`
	Title       *string    `json:"title"`
	Genre       *string    `json:"genre"`
	YearPublic  *int       `json:"year_public"`
	YearRead    *int       `json:"year_read"`
	Grade       *int       `json:"grade"`
	Description *string    `json:"description"`
}