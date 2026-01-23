package usersService

import "rate_books/internal/storage/repos/users"

type UsersService struct {
	usersRepo *users.Repo
}

func NewUsersService(usersRepo *users.Repo) *UsersService {
	return &UsersService{usersRepo: usersRepo}
}
