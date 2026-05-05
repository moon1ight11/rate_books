package handlers

import (
	"context"
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/authorsService"
	"rate_books/pkg/logger"
	"time"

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
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	var author models.AuthorCreate
	if err := c.BodyParser(&author); err != nil {
		a.logger.Error("Error in CrateteAuthor", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	authorId, err := a.authorsService.CreateAuthor(ctx, author)
	if err != nil {
		a.logger.Error("Error in CrateteAuthor", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	a.logger.Info("Author created", "author", authorId)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"authorId": authorId,
	})
}

func (a *AuthorsHandler) GetAuthorById(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	idStr := c.Params("author_id")
	authorId, err := uuid.Parse(idStr)
	if err != nil {
		a.logger.Error("Error in GetAuthorById", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	author, err := a.authorsService.GetAuthorByID(ctx, authorId)
	if err != nil {
		a.logger.Error("Error in GetAuthorById", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"author": author,
	})
}

func (a *AuthorsHandler) TopTenAuthors(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	authors, err := a.authorsService.TenBestAuthors(ctx)
	if err != nil {
		a.logger.Error("Error in TopTenAuthors", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"authors": authors,
	})
}

func (a *AuthorsHandler) GetAllUserAuthors(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	userID, err := getUserIDFromLocals(c)
	if err != nil {
		a.logger.Error("Error in GetAllUserAuthors", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	authors, err := a.authorsService.GetAllUserAuthors(ctx, userID)
	if err != nil {
		a.logger.Error("Error in GetAllUserAuthors", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"authors": authors,
	})
}

func (a *AuthorsHandler) GetAllAuthors(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	authors, err := a.authorsService.GetAllAuthors(ctx)
	if err != nil {
		a.logger.Error("Error in GetAllAuthors", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"authors": authors,
	})
}

func (a *AuthorsHandler) UpdateAuthor(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	idStr := c.Params("author_id")
	authorId, err := uuid.Parse(idStr)
	if err != nil {
		a.logger.Error("Error in UpdateAuthor", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	var author models.AuthorUpdate
	if err := c.BodyParser(&author); err != nil {
		a.logger.Error("Error in UpdateAuthor", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	author.Id = authorId

	updatedAuthor, err := a.authorsService.UpdateAuthor(ctx, author)
	if err != nil {
		a.logger.Error("Error in UpdateAuthor", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	a.logger.Info("Author updated", "author", authorId)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"updatedAuthor": updatedAuthor,
	})
}
