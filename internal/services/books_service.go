package services

import "rate_books/internal/storage/repos/books"

type BooksService struct {
	booksRepo *books.Repo
}

func NewBooksService (booksRepo *books.Repo) *BooksService {
	return &BooksService{booksRepo: booksRepo}
}