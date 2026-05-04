package handlers

import (
	"log"
	"strings"

	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/usersService"
	"rate_books/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	usersService *usersService.UsersService
	jwtService   jwt.TokenService
	logger       logger.Logger
}

func NewAuthHandler(
	userService *usersService.UsersService,
	jwtService jwt.TokenService,
	logger logger.Logger,
) *AuthHandler {
	return &AuthHandler{
		usersService: userService,
		jwtService:   jwtService,
		logger:       logger,
	}
}

func (u *AuthHandler) SignUp(c *fiber.Ctx) error {
	var user models.UserRegister
	if err := c.BodyParser(&user); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if strings.TrimSpace(user.Name) == "" {
		log.Println("Name is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name is empty",
		})
	}
	if strings.TrimSpace(user.Email) == "" {
		log.Println("Email is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email is empty",
		})
	}
	if strings.TrimSpace(user.Password) == "" {
		log.Println("Password is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Password is empty",
		})
	}

	exist, err := u.usersService.UserCheck(user.Email, user.Name)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	if exist {
		log.Println("Name or email already exist")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name or email already exist",
		})
	}

	userId, err := u.usersService.UserAdd(user)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	token, err := u.jwtService.GenerateToken(userId, user.Name, user.Email, user.Role)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "cookie",
		Value:    token,
		Path:     "/",
		MaxAge:   3600,
		HTTPOnly: true,
		Secure:   false,
	})

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user_id": userId,
	})
}

func (u *AuthHandler) SignIn(c *fiber.Ctx) error {
	var user models.UserAutorization
	if err := c.BodyParser(&user); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if strings.TrimSpace(user.Password) == "" {
		log.Println("Password is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Password is empty",
		})
	}
	if strings.TrimSpace(user.Email) == "" {
		log.Println("Email is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email is empty",
		})
	}

	foundUser, err := u.usersService.UserVerification(user)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	token, err := u.jwtService.GenerateToken(foundUser.Id, foundUser.Name, foundUser.Email, foundUser.Role)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "cookie",
		Value:    token,
		Path:     "/",
		MaxAge:   3600,
		HTTPOnly: true,
		Secure:   false,
	})

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user_id": foundUser.Id,
	})
}

func (u *AuthHandler) SignOut(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "cookie",
		Value:    "1",
		Path:     "/",
		MaxAge:   -1,
		HTTPOnly: false,
		Secure:   false,
	})

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "success",
	})
}
