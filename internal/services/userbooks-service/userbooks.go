package userbooksservice

import (
	"rate_books/internal/repos/authors"
	"rate_books/internal/repos/books"
	"rate_books/internal/repos/db"
	"rate_books/internal/repos/stats"
	"rate_books/internal/repos/users"

	"github.com/google/uuid"
)

type UserBookService struct {
	ub         users.UserBookRepo
	books      books.BookRepo
	authors    authors.AuthorRepo
	bookGenres books.BookGenreRepo
	stats      stats.StatsRepo
	tx         db.TxManager
	coverQueue CoverQueue
}

type CoverQueue interface {
	EnqueueBook(bookID uuid.UUID, title, authorLastName string)
}

func NewUserBookService(
	ub users.UserBookRepo,
	books books.BookRepo,
	authors authors.AuthorRepo,
	bg books.BookGenreRepo,
	stats stats.StatsRepo,
	tx db.TxManager,
	cq CoverQueue,
) *UserBookService {
	return &UserBookService{ub: ub, books: books, authors: authors, bookGenres: bg, stats: stats, tx: tx, coverQueue: cq}
}
