package handlers

import (
	"rate_books/internal/jwt"
	"rate_books/internal/services"
)

type UsersHandler struct {
	usersService *services.UsersService
	jwtService jwt.TokenService
}

func NewUsersHandler(usersService *services.UsersService, jwtService jwt.TokenService) *UsersHandler {
	return &UsersHandler{
		usersService: usersService,
		jwtService:  jwtService}
}