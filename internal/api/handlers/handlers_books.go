package handlers

import (
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/booksService"
	"rate_books/pkg/logger"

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

	bookId, err := b.booksService.CreateBook(book, userId)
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

	book, err := b.booksService.GetOneBook(bookId, userId)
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
	books, err := b.booksService.TenBestBooks()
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
	userId, err := getUserIDFromLocals(c)
	if err != nil {
		b.logger.Error("Error in GetAllUserBooks", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	books, err := b.booksService.GetAllUserBooks(userId)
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
	books, err := b.booksService.GetAllBooks()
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

	book, err := b.booksService.UpdateBook(updatedBook, userId)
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

	book, err := b.booksService.UpdateBook(updatedBook, updatedBook.UserId)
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

	err = b.booksService.DeleteBook(bookId, userID)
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
	idStr := c.Params("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		b.logger.Error("Error in DeleteAnyBook", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	err = b.booksService.DeleteAnyBook(bookId)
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
