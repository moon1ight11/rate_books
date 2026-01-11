package handlers

import (
	"rate_books/internal/api/jwt"
	"rate_books/internal/services/authors"
)

type AuthorsHandler struct {
	authorsService *authors.AuthorsService
	jwtService jwt.TokenService
}

func NewAuthorsHandler(authorsService *authors.AuthorsService, jwtService jwt.TokenService) *AuthorsHandler {
	return &AuthorsHandler{
		authorsService: authorsService,
		jwtService:  jwtService}
}