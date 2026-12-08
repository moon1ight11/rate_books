package authservice

import (
	"rate_books/internal/repos/users"
)

type AuthService struct {
	users     users.UserRepo
	jwtSecret []byte
}

func NewAuthService(users users.UserRepo, jwtSecret string) *AuthService {
	return &AuthService{users: users, jwtSecret: []byte(jwtSecret)}
}
