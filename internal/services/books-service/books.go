package booksservice

import (
	"rate_books/internal/repos/books"
	"rate_books/internal/repos/db"
	"rate_books/internal/repos/users"
)

type BookService struct {
	books      books.BookRepo
	bookGenres books.BookGenreRepo
	ub         users.UserBookRepo
	tx         db.TxManager
}

func NewBookService(
	books books.BookRepo,
	bookGenres books.BookGenreRepo,
	ub users.UserBookRepo,
	tx db.TxManager,
) *BookService {
	return &BookService{books: books, bookGenres: bookGenres, ub: ub, tx: tx}
}
