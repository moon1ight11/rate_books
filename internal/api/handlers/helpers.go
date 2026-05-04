package handlers

import (
	"rate_books/internal/api/models"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func getUserIDFromLocals(c *fiber.Ctx) (uuid.UUID, error) {
	userIDValue := c.Locals("UserId")
	if userIDValue == nil {
		return uuid.Nil, fiber.NewError(fiber.StatusForbidden, "User ID not found")
	}

	userID, ok := userIDValue.(uuid.UUID)
	if !ok {
		return uuid.Nil, fiber.NewError(fiber.StatusBadRequest, "Invalid user ID type")
	}

	return userID, nil
}

func validateBookUpdate(book *models.UpdateBook) error {
	if book.Title != nil {
		if strings.TrimSpace(*book.Title) == "" {
			return fiber.NewError(fiber.StatusBadRequest, "New title is empty")
		}
	}
	if book.AuthorId != nil {
		if *book.AuthorId == uuid.Nil {
			return fiber.NewError(fiber.StatusBadRequest, "New author Id is empty")
		}
	}
	if book.Genre != nil {
		if strings.TrimSpace(*book.Genre) == "" {
			return fiber.NewError(fiber.StatusBadRequest, "New genre is empty")
		}
	}
	if book.Description != nil {
		if strings.TrimSpace(*book.Description) == "" {
			return fiber.NewError(fiber.StatusBadRequest, "New description is empty")
		}
	}
	if book.Grade != nil {
		if *book.Grade > 10 || *book.Grade < 0 {
			return fiber.NewError(fiber.StatusBadRequest, "Wrong grade")
		}
	}
	return nil
}