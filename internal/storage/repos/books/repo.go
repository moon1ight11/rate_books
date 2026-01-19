package books

import "rate_books/internal/storage"

type Repo struct {
	storage.DataBase
}

func NewBooksRepo(db *storage.DataBase) *Repo {
	return &Repo{DataBase: *db}
}
