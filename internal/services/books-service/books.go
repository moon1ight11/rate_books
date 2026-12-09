package booksservice

import (
	"rate_books/internal/repos/books"
	"rate_books/internal/repos/covers"
	"rate_books/internal/repos/db"
	"rate_books/internal/repos/users"
)

type BookService struct {
	books      books.BookRepo
	bookGenres books.BookGenreRepo
	covers     covers.CoverRepo
	ub         users.UserBookRepo
	tx         db.TxManager
}

func NewBookService(
	books books.BookRepo,
	bookGenres books.BookGenreRepo,
	covers covers.CoverRepo,
	ub users.UserBookRepo,
	tx db.TxManager,
) *BookService {
	return &BookService{books: books, bookGenres: bookGenres, covers: covers, ub: ub, tx: tx}
}
