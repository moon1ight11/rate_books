package handlers

import (
	"log"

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
		return err
	}

	var book models.BookCreate
	if err := c.BodyParser(&book); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	bookId, err := b.booksService.CreateBook(book, userId)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"bookId": bookId,
	})
}

func (b *BooksHandler) GetOneBook(c *fiber.Ctx) error {
	userId, err := getUserIDFromLocals(c)
	if err != nil {
		return err
	}

	idStr := c.Params("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error in parse uuid",
		})
	}

	book, err := b.booksService.GetOneBook(bookId, userId)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"book": book,
	})
}

func (b *BooksHandler) TopTenBooks(c *fiber.Ctx) error {
	books, err := b.booksService.TenBestBooks()
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"books": books,
	})
}

func (b *BooksHandler) GetAllUserBooks(c *fiber.Ctx) error {
	userId, err := getUserIDFromLocals(c)
	if err != nil {
		return err
	}

	books, err := b.booksService.GetAllUserBooks(userId)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"books": books,
	})
}

func (b *BooksHandler) GetAllBooks(c *fiber.Ctx) error {
	books, err := b.booksService.GetAllBooks()
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"books": books,
	})
}

func (b *BooksHandler) UpdateBook(c *fiber.Ctx) error {
	userId, err := getUserIDFromLocals(c)
	if err != nil {
		return err
	}

	idStr := c.Params("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error in parse uuid",
		})
	}

	var updatedBook models.UpdateBook
	if err := c.BodyParser(&updatedBook); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	updatedBook.Id = bookId
	updatedBook.UserId = userId

	if err := validateBookUpdate(&updatedBook); err != nil {
		return err
	}

	book, err := b.booksService.UpdateBook(updatedBook, userId)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"book": book,
	})
}

func (b *BooksHandler) UpdateAnyBook(c *fiber.Ctx) error {
	var updatedBook models.UpdateBook
	if err := c.BodyParser(&updatedBook); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if err := validateBookUpdate(&updatedBook); err != nil {
		return err
	}

	book, err := b.booksService.UpdateBook(updatedBook, updatedBook.UserId)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"book": book,
	})
}

func (b *BooksHandler) DeleteBook(c *fiber.Ctx) error {
	userID, err := getUserIDFromLocals(c)
	if err != nil {
		return err
	}

	idStr := c.Params("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error in parse uuid",
		})
	}

	err = b.booksService.DeleteBook(bookId, userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "successfull delete",
	})
}

func (b *BooksHandler) DeleteAnyBook(c *fiber.Ctx) error {
	idStr := c.Params("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error in parse uuid",
		})
	}

	err = b.booksService.DeleteAnyBook(bookId)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "successfull delete",
	})
}
