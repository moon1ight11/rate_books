package handlers

import (
	"log"

	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/authorsService"
	"rate_books/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AuthorsHandler struct {
	authorsService *authorsService.AuthorsService
	jwtService     jwt.TokenService
	logger         logger.Logger
}

func NewAuthorsHandler(
	authorsService *authorsService.AuthorsService,
	jwtService jwt.TokenService,
	logger logger.Logger,
) *AuthorsHandler {
	return &AuthorsHandler{
		authorsService: authorsService,
		jwtService:     jwtService,
		logger:         logger,
	}
}

func (a *AuthorsHandler) CreateAuthor(c *fiber.Ctx) error {
	var author models.AuthorCreate
	if err := c.BodyParser(&author); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	authorId, err := a.authorsService.CreateAuthor(author)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"authorId": authorId,
	})
}

func (a *AuthorsHandler) GetAuthorById(c *fiber.Ctx) error {
	idStr := c.Params("author_id")
	authorId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error in parse uuid",
		})
	}

	author, err := a.authorsService.GetAuthorByID(authorId)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"author": author,
	})
}

func (a *AuthorsHandler) TopTenAuthors(c *fiber.Ctx) error {
	authors, err := a.authorsService.TenBestAuthors()
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"authors": authors,
	})
}

func (a *AuthorsHandler) GetAllUserAuthors(c *fiber.Ctx) error {
	userID, err := getUserIDFromLocals(c)
	if err != nil {
		return err
	}

	authors, err := a.authorsService.GetAllUserAuthors(userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"authors": authors,
	})
}

func (a *AuthorsHandler) GetAllAuthors(c *fiber.Ctx) error {
	authors, err := a.authorsService.GetAllAuthors()
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"authors": authors,
	})
}

func (a *AuthorsHandler) UpdateAuthor(c *fiber.Ctx) error {
	idStr := c.Params("author_id")
	authorId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error in parse uuid",
		})
	}

	var author models.AuthorUpdate
	if err := c.BodyParser(&author); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	author.Id = authorId

	updatedAuthor, err := a.authorsService.UpdateAuthor(author)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"updatedAuthor": updatedAuthor,
	})
}
