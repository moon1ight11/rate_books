package books

import "rate_books/internal/repos"

type Repo struct {
	repos.DataBase
}

func NewBooksRepo(db *repos.DataBase) *Repo {
	return &Repo{DataBase: *db}
}
