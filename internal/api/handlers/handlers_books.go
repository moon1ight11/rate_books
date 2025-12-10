package handlers

import (
	"rate_books/internal/jwt"
	"rate_books/internal/services"
)

type BooksHandler struct {
	booksService *services.BooksService
	jwtService jwt.TokenService
}

func NewBooksHandler(booksService *services.BooksService, jwtService jwt.TokenService) *BooksHandler {
	return &BooksHandler{
		booksService: booksService,
		jwtService:  jwtService}
}