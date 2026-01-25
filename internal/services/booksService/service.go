package booksService

import (
	"rate_books/internal/services/authorsService"
	"rate_books/internal/storage/repos/books"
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
