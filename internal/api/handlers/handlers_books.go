package handlers

import (
	"context"
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/booksService"
	"rate_books/pkg/logger"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type BooksHandler struct {
	booksService *booksService.BooksService
	jwtService   jwt.TokenService
	logger       logger.Logger
}

func NewBooksHandler(
	booksService *booksService.BooksService,
	jwtService jwt.TokenService,
	logger logger.Logger,
) *BooksHandler {
	return &BooksHandler{
		booksService: booksService,
		jwtService:   jwtService,
		logger:       logger,
	}
}

func (b *BooksHandler) CreateBook(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	userId, err := getUserIDFromLocals(c)
	if err != nil {
		b.logger.Error("Error in CreateBook", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var book models.BookCreate
	if err := c.BodyParser(&book); err != nil {
		b.logger.Error("Error in CreateBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	bookId, err := b.booksService.CreateBook(ctx, book, userId)
	if err != nil {
		b.logger.Error("Error in CreateBook", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	b.logger.Info("Book created", "book", bookId)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"bookId": bookId,
	})
}

func (b *BooksHandler) GetOneBook(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	userId, err := getUserIDFromLocals(c)
	if err != nil {
		b.logger.Error("Error in GetOneBook", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	idStr := c.Params("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		b.logger.Error("Error in GetOneBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	book, err := b.booksService.GetOneBook(ctx, bookId, userId)
	if err != nil {
		b.logger.Error("Error in GetOneBook", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"book": book,
	})
}

func (b *BooksHandler) TopTenBooks(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	books, err := b.booksService.TenBestBooks(ctx)
	if err != nil {
		b.logger.Error("Error in TopTenBooks", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"books": books,
	})
}

func (b *BooksHandler) GetAllUserBooks(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	userId, err := getUserIDFromLocals(c)
	if err != nil {
		b.logger.Error("Error in GetAllUserBooks", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	books, err := b.booksService.GetAllUserBooks(ctx, userId)
	if err != nil {
		b.logger.Error("Error in GetAllUserBooks", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"books": books,
	})
}

func (b *BooksHandler) GetAllBooks(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	books, err := b.booksService.GetAllBooks(ctx)
	if err != nil {
		b.logger.Error("Error in GetAllBooks", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"books": books,
	})
}

func (b *BooksHandler) UpdateBook(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	userId, err := getUserIDFromLocals(c)
	if err != nil {
		b.logger.Error("Error in UpdateBook", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	idStr := c.Params("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		b.logger.Error("Error in UpdateBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	var updatedBook models.UpdateBook
	if err := c.BodyParser(&updatedBook); err != nil {
		b.logger.Error("Error in UpdateBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	updatedBook.Id = bookId
	updatedBook.UserId = userId

	if err := validateBookUpdate(&updatedBook); err != nil {
		b.logger.Error("Error in UpdateBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	book, err := b.booksService.UpdateBook(ctx, updatedBook, userId)
	if err != nil {
		b.logger.Error("Error in UpdateBook", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	b.logger.Info("Book updated", "book", bookId)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"book": book,
	})
}

func (b *BooksHandler) UpdateAnyBook(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	var updatedBook models.UpdateBook
	if err := c.BodyParser(&updatedBook); err != nil {
		b.logger.Error("Error in UpdateAnyBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	if err := validateBookUpdate(&updatedBook); err != nil {
		b.logger.Error("Error in UpdateAnyBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	book, err := b.booksService.UpdateAnyBook(ctx, updatedBook)
	if err != nil {
		b.logger.Error("Error in UpdateAnyBook", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	b.logger.Info("Book updated", "book", book.Id)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"book": book,
	})
}

func (b *BooksHandler) DeleteBook(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	userID, err := getUserIDFromLocals(c)
	if err != nil {
		b.logger.Error("Error in DeleteBook", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	idStr := c.Params("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		b.logger.Error("Error in DeleteBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	err = b.booksService.DeleteBook(ctx, bookId, userID)
	if err != nil {
		b.logger.Error("Error in DeleteBook", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	b.logger.Info("Book deleted", "book", bookId)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "successfull delete",
	})
}

func (b *BooksHandler) DeleteAnyBook(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	idStr := c.Params("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		b.logger.Error("Error in DeleteAnyBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	err = b.booksService.DeleteAnyBook(ctx, bookId)
	if err != nil {
		b.logger.Error("Error in DeleteAnyBook", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	b.logger.Info("Book deleted", "book", bookId)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "successfull delete",
	})
}
