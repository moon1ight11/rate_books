package coverhandlers

import (
	coversservice "rate_books/internal/services/covers-service"
)

type CoverHandler struct {
	Covers *coversservice.CoverService
}
