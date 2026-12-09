package authorhandlers

import (
	authorsservice "rate_books/internal/services/authors-service"
)

type AuthorHandler struct {
	Authors *authorsservice.AuthorService
}
