package authorsservice

import (
	"rate_books/internal/repos/authors"
	"rate_books/internal/repos/books"
	"rate_books/internal/repos/covers"
	"rate_books/internal/repos/db"
	"rate_books/internal/repos/users"
)

type AuthorService struct {
	authors    authors.AuthorRepo
	books      books.BookRepo
	bookGenres books.BookGenreRepo
	covers     covers.CoverRepo
	ub         users.UserBookRepo
	tx         db.TxManager
}

func NewAuthorService(
	authors authors.AuthorRepo,
	books books.BookRepo,
	bookGenres books.BookGenreRepo,
	covers covers.CoverRepo,
	ub users.UserBookRepo,
	tx db.TxManager,
) *AuthorService {
	return &AuthorService{
		authors:    authors,
		books:      books,
		bookGenres: bookGenres,
		covers:     covers,
		ub:         ub,
		tx:         tx,
	}
}
