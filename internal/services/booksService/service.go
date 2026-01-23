package booksService

import (
	"rate_books/internal/services/authorsService"
	"rate_books/internal/storage/repos/books"
)

type BooksService struct {
	booksRepo *books.Repo
	authorsService.AuthorsService
}

func NewBooksService(booksRepo *books.Repo) *BooksService {
	return &BooksService{booksRepo: booksRepo}
}
