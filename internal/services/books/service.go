package books

import (
	"rate_books/internal/services/authors"
	"rate_books/internal/storage/repos/books"
)

type BooksService struct {
	booksRepo *books.Repo
	authors.AuthorsService
}

func NewBooksService(booksRepo *books.Repo) *BooksService {
	return &BooksService{booksRepo: booksRepo}
}
