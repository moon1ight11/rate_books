package usersservice

import "rate_books/internal/models"

type UpdateProfileInput struct {
	Username  *string
	Email     *string
	BirthDate *string
}

type UserWithCount struct {
	*models.User
	BooksCount int `json:"books_count"`
}
