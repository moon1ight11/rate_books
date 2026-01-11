package handlers

import (
	"rate_books/internal/api/jwt"
	"rate_books/internal/services/books"
)

type BooksHandler struct {
	booksService *books.BooksService
	jwtService jwt.TokenService
}

func NewBooksHandler(booksService *books.BooksService, jwtService jwt.TokenService) *BooksHandler {
	return &BooksHandler{
		booksService: booksService,
		jwtService:  jwtService}
}
