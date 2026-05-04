package users

import "rate_books/internal/repos"

type Repo struct {
	repos.DataBase
}

func NewUserRepo(db *repos.DataBase) *Repo {
	return &Repo{DataBase: *db}
}
