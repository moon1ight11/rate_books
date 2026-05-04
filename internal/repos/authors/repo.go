package authors

import "rate_books/internal/repos"

type Repo struct {
	repos.DataBase
}

func NewAuthorsRepo(db *repos.DataBase) *Repo {
	return &Repo{DataBase: *db}
}
