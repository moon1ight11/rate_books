package coversservice

import (
	"rate_books/internal/repos/books"
	"rate_books/internal/repos/covers"
)

type CoverService struct {
	covers    covers.CoverRepo
	books     books.BookRepo
	uploadDir string
}

func NewCoverService(c covers.CoverRepo, b books.BookRepo, uploadDir string) *CoverService {
	return &CoverService{covers: c, books: b, uploadDir: uploadDir}
}
