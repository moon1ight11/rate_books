package booksService

import (
	"rate_books/internal/repos/books"
	"rate_books/internal/services/authorsService"
)

type BooksService struct {
	booksRepo      *books.Repo
	authorsService *authorsService.AuthorsService
}

func NewBooksService(booksRepo *books.Repo, authorsService *authorsService.AuthorsService) *BooksService {
	return &BooksService{
		booksRepo:      booksRepo,
		authorsService: authorsService,
	}
}
