package authors

import "rate_books/internal/storage"

type Repo struct {
	storage.DataBase
}

func NewAuthorsRepo(db *storage.DataBase) *Repo {
	return &Repo{DataBase: *db}
}
