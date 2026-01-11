package handlers

import (
	"rate_books/internal/api/jwt"
	"rate_books/internal/services/users"
)

type UsersHandler struct {
	usersService *users.UsersService
	jwtService jwt.TokenService
}

func NewUsersHandler(usersService *users.UsersService, jwtService jwt.TokenService) *UsersHandler {
	return &UsersHandler{
		usersService: usersService,
		jwtService:  jwtService}
}
