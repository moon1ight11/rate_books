package genrehandlers

import (
	genresservice "rate_books/internal/services/genres-service"
)

type GenreHandler struct {
	Genres *genresservice.GenreService
}
