package mybookshandlers

import (
	userbooksservice "rate_books/internal/services/userbooks-service"
)

type MyBooksHandler struct {
	Ub *userbooksservice.UserBookService
}
