package usersservice

import "rate_books/internal/repos/users"

type UserService struct {
	users     users.UserRepo
	userBooks users.UserBookRepo
}

func NewUserService(users users.UserRepo, ub users.UserBookRepo) *UserService {
	return &UserService{users: users, userBooks: ub}
}
