package handlers

import servicescontainer "rate_books/internal/services/services-container"

type Handlers struct {
	Auth    *AuthHandler
	Users   *UserHandler
	Authors *AuthorHandler
	Books   *BookHandler
	Genres  *GenreHandler
	MyBooks *MyBooksHandler
	Covers  *CoverHandler
	Admin   *AdminHandler
	Health  *HealthHandler
}

func New(s *servicescontainer.Services) *Handlers {
	return &Handlers{
		Auth:    &AuthHandler{auth: s.Auth},
		Users:   &UserHandler{users: s.Users},
		Authors: &AuthorHandler{authors: s.Authors},
		Books:   &BookHandler{books: s.Books},
		Genres:  &GenreHandler{genres: s.Genres},
		MyBooks: &MyBooksHandler{ub: s.UserBooks},
		Covers:  &CoverHandler{covers: s.Covers},
		Admin:   &AdminHandler{Admin: s.Admin},
		Health:  &HealthHandler{},
	}
}
