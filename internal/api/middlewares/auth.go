package middlewares

import (
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

// аус - мидлвар для всех
func Auth(jwtService jwt.TokenService, logger logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// получаем куки
		cookie := c.Cookies("cookie")
		if cookie == "" {
			logger.Error("Cookie not found")
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Cookie not found",
			})
		}

		// парсим токен
		claims := jwt.Claims{}
		token, err := jwtService.ParseToken(cookie, &claims)
		if err != nil {
			logger.Error("Error in parse token", "error", err)
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "error in parse token",
			})
		}

		if !token.Valid {
			logger.Error("Token not valid")
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Token not valid",
			})
		}

		// прокидываем данные в контекст
		c.Locals("UserId", *claims.UserId)
		c.Locals("UserRole", claims.Role)

		return c.Next()
	}
}

// мидлвар для базового
func AuthUser(logger logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		UserRole, ok := c.Locals("UserRole").(models.Role)
		if !ok {
			logger.Error("Error in get User role")
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "User role not found",
			})
		}

		if UserRole != models.RoleBasic && UserRole != models.RoleAdmin {
			logger.Error("Access violation: you are not 'User'")
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Access violation",
			})
		}

		return c.Next()
	}
}

// мидлвар для админа
func AuthAdmin(logger logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		UserRole, ok := c.Locals("UserRole").(models.Role)
		if !ok {
			logger.Error("Error in get User role")
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "User role not found",
			})
		}

		if UserRole != models.RoleAdmin {
			logger.Error("Access violation: you are not 'Admin'")
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Access violation",
			})
		}

		return c.Next()
	}
}
