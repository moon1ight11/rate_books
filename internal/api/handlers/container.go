package handlers

import (
	adminhandlers "rate_books/internal/api/handlers/admin-handlers"
	authhandlers "rate_books/internal/api/handlers/auth-handlers"
	authorhandlers "rate_books/internal/api/handlers/author-handlers"
	bookhandlers "rate_books/internal/api/handlers/book-handlers"
	coverhandlers "rate_books/internal/api/handlers/cover-handlers"
	genrehandlers "rate_books/internal/api/handlers/genre-handlers"
	mybookshandlers "rate_books/internal/api/handlers/my-books-handlers"
	userhandlers "rate_books/internal/api/handlers/user-handlers"
	servicescontainer "rate_books/internal/services/services-container"
)

type Handlers struct {
	Auth    *authhandlers.AuthHandler
	Users   *userhandlers.UserHandler
	Authors *authorhandlers.AuthorHandler
	Books   *bookhandlers.BookHandler
	Genres  *genrehandlers.GenreHandler
	MyBooks *mybookshandlers.MyBooksHandler
	Covers  *coverhandlers.CoverHandler
	Admin   *adminhandlers.AdminHandler
	Health  *HealthHandler
}

func New(s *servicescontainer.Services) *Handlers {
	return &Handlers{
		Auth:    &authhandlers.AuthHandler{Auth: s.Auth},
		Users:   &userhandlers.UserHandler{Users: s.Users},
		Authors: &authorhandlers.AuthorHandler{Authors: s.Authors},
		Books:   &bookhandlers.BookHandler{Books: s.Books},
		Genres:  &genrehandlers.GenreHandler{Genres: s.Genres},
		MyBooks: &mybookshandlers.MyBooksHandler{Ub: s.UserBooks},
		Covers:  &coverhandlers.CoverHandler{Covers: s.Covers},
		Admin:   &adminhandlers.AdminHandler{Admin: s.Admin},
		Health:  &HealthHandler{},
	}
}
