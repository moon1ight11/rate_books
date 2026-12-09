package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID  `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"`
	BirthDate    *time.Time `json:"birth_date"`
	IsAdmin      bool       `json:"is_admin"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type Genre struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	BooksCount int       `json:"books_count,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Author struct {
	ID         uuid.UUID  `json:"id"`
	FirstName  string     `json:"first_name"`
	LastName   string     `json:"last_name"`
	MiddleName *string    `json:"middle_name"`
	BirthDate  *time.Time `json:"birth_date"`
	Country    *string    `json:"country"`
	Bio        *string    `json:"bio"`
	PhotoPath  *string    `json:"photo_path,omitempty"`
	CreatedBy  *uuid.UUID `json:"created_by"`
	DeletedAt  *time.Time `json:"-"`

	BirthDatePrecision *string   `json:"birth_date_precision,omitempty"`
	BooksCount         int       `json:"books_count,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type Book struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	AuthorID    uuid.UUID  `json:"author_id"`
	ReleaseDate *time.Time `json:"release_date"`
	CreatedBy   *uuid.UUID `json:"created_by"`
	DeletedAt   *time.Time `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	ReleaseDatePrecision *string `json:"release_date_precision,omitempty"`

	Author     *Author `json:"author,omitempty"`
	Genres     []Genre `json:"genres,omitempty"`
	CoverPath  *string `json:"cover_path,omitempty"`
	ReadersCnt int     `json:"readers_count,omitempty"`
}

type Cover struct {
	BookID    uuid.UUID `json:"book_id"`
	FilePath  string    `json:"file_path"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CoverCandidate struct {
	BookID    uuid.UUID `json:"book_id"`
	Idx       int       `json:"idx"`
	FilePath  string    `json:"file_path"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

type UserBook struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	BookID    uuid.UUID  `json:"book_id"`
	Status    string     `json:"status"`
	Rating    *int       `json:"rating"`
	ReadDate  *time.Time `json:"read_date"`
	Comment   *string    `json:"comment"`
	DeletedAt *time.Time `json:"-"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	ReadDatePrecision *string `json:"read_date_precision,omitempty"`

	Book *Book `json:"book,omitempty"`
}
