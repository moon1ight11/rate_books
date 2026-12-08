package servicescontainer

import (
	"rate_books/internal/repos/authors"
	"rate_books/internal/repos/books"
	"rate_books/internal/repos/covers"
	"rate_books/internal/repos/db"
	"rate_books/internal/repos/genres"
	"rate_books/internal/repos/stats"
	"rate_books/internal/repos/users"
	adminservice "rate_books/internal/services/admin-service"
	authservice "rate_books/internal/services/auth-service"
	authorsservice "rate_books/internal/services/authors-service"
	booksservice "rate_books/internal/services/books-service"
	coversservice "rate_books/internal/services/covers-service"
	genresservice "rate_books/internal/services/genres-service"
	userbooksservice "rate_books/internal/services/userbooks-service"
	usersservice "rate_books/internal/services/users-service"
)

type Services struct {
	Auth      *authservice.AuthService
	Users     *usersservice.UserService
	Authors   *authorsservice.AuthorService
	Books     *booksservice.BookService
	Genres    *genresservice.GenreService
	UserBooks *userbooksservice.UserBookService
	Covers    *coversservice.CoverService
	Admin     *adminservice.AdminService
}

func New(
	repos *Repos,
	jwtSecret string,
	coverQueue userbooksservice.CoverQueue,
	uploadDir string,
	authorPhotoDir string,
) *Services {
	return &Services{
		Auth:      authservice.NewAuthService(repos.Users, jwtSecret),
		Users:     usersservice.NewUserService(repos.Users, repos.UserBooks),
		Authors:   authorsservice.NewAuthorService(repos.Authors, repos.Books, repos.BookGenres, repos.Covers, repos.UserBooks, repos.Tx, authorPhotoDir),
		Books:     booksservice.NewBookService(repos.Books, repos.BookGenres, repos.Covers, repos.UserBooks, repos.Tx),
		Genres:    genresservice.NewGenreService(repos.Genres),
		UserBooks: userbooksservice.NewUserBookService(repos.UserBooks, repos.Books, repos.Authors, repos.BookGenres, repos.Stats, repos.Tx, coverQueue),
		Covers:    coversservice.NewCoverService(repos.Covers, repos.Books, uploadDir),
		Admin:     adminservice.NewAdminService(repos.Stats),
	}
}

type Repos struct {
	Users      users.UserRepo
	Genres     genres.GenreRepo
	Authors    authors.AuthorRepo
	Books      books.BookRepo
	BookGenres books.BookGenreRepo
	Covers     covers.CoverRepo
	UserBooks  users.UserBookRepo
	Stats      stats.StatsRepo
	Tx         db.TxManager
}
