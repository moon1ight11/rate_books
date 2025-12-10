package handlers

import (
	"rate_books/internal/jwt"
	"rate_books/internal/services"
)

type AuthorsHandler struct {
	authorsService *services.AuthorsService
	jwtService jwt.TokenService
}

func NewAuthorsHandler(authorsService *services.AuthorsService, jwtService jwt.TokenService) *AuthorsHandler {
	return &AuthorsHandler{
		authorsService: authorsService,
		jwtService:  jwtService}
}