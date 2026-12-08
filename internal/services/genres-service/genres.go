package genresservice

import "rate_books/internal/repos/genres"

type GenreService struct {
	genres genres.GenreRepo
}

func NewGenreService(g genres.GenreRepo) *GenreService {
	return &GenreService{genres: g}
}
