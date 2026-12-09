package bookhandlers

import (
	booksservice "rate_books/internal/services/books-service"
)

type BookHandler struct {
	Books *booksservice.BookService
}
