package models

import (
	"github.com/google/uuid"
	"time"
)

// создание книги
type BookCreate struct {
	Title       string    `json:"title"`
	AuthorId    uuid.UUID `json:"author_id"`
	Genre       string    `json:"genre"`
	YearPublic  int       `json:"year_public"`
	YearRead    int       `json:"year_read"`
	Grade       int       `json:"grade"`
	Description string    `json:"description"`
}

// получение книги
type GetBook struct {
	Id          uuid.UUID `json:"book_id"`
	Title       string    `json:"title"`
	AuthorName  string    `json:"author_name"`
	Genre       string    `json:"genre"`
	YearPublic  int       `json:"year_public"`
	YearRead    int       `json:"year_read"`
	Grade       int       `json:"grade"`
	Description string    `json:"description"`
}

// топ-книг
type GetTopBooks struct {
	Title       string  `json:"title"`
	AuthorName  string  `json:"author_name"`
	YearPublic  int     `json:"year_public"`
	AverageRate float64 `json:"average_rate"`
	NumReaders  int     `json:"num_readers"`
}

// обновление книги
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

// структура книги для админа (полная)
type BookForAdmin struct {
	BookCreate
	Id        uuid.UUID  `json:"book_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
