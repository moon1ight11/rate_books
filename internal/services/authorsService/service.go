package authorsService

import "rate_books/internal/storage/repos/authors"

type AuthorsService struct {
	authorsRepo *authors.Repo
}

func NewAuthorsService(authorsRepo *authors.Repo) *AuthorsService {
	return &AuthorsService{authorsRepo: authorsRepo}
}
