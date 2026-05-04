package handlers

import (
	"log"
	"regexp"
	"strings"

	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/usersService"
	"rate_books/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UsersHandler struct {
	usersService *usersService.UsersService
	jwtService   jwt.TokenService
	logger       logger.Logger
}

func NewUsersHandler(
	usersService *usersService.UsersService,
	jwtService jwt.TokenService,
	logger logger.Logger,
) *UsersHandler {
	return &UsersHandler{
		usersService: usersService,
		jwtService:   jwtService,
		logger:       logger,
	}
}

// CreateAdmin - создание админа
func (u *UsersHandler) CreateAdmin(c *fiber.Ctx) error {
	var user models.UserRegister
	if err := c.BodyParser(&user); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if strings.TrimSpace(user.Name) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name is empty",
		})
	}

	if strings.TrimSpace(user.Email) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email is empty",
		})
	}

	if strings.TrimSpace(user.Password) == "" {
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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name or email already exist",
		})
	}

	userId, err := u.usersService.CreateAdmin(user)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user_id": userId,
	})
}

// GetUser - получение данных пользователя
func (u *UsersHandler) GetUser(c *fiber.Ctx) error {
	userID, err := getUserIDFromLocals(c)
	if err != nil {
		return err
	}

	user, err := u.usersService.UserGet(userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user": user,
	})
}

// GetOneUser - получение одного пользователя (для админа)
func (u *UsersHandler) GetOneUser(c *fiber.Ctx) error {
	idStr := c.Params("user_id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error in parse uuid",
		})
	}

	user, err := u.usersService.UserGet(userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user": user,
	})
}

// GetAllUsers - получение списка юзеров с фильтром на роль
func (u *UsersHandler) GetAllUsers(c *fiber.Ctx) error {
	role := models.Role(c.Query("role"))

	users, err := u.usersService.UsersByRoleGet(role)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"users": users,
	})
}

// UpdateUser - обновление пользователя
func (u *UsersHandler) UpdateUser(c *fiber.Ctx) error {
	userID, err := getUserIDFromLocals(c)
	if err != nil {
		return err
	}

	var updatedUser models.UserUpdate
	updatedUser.ID = userID

	if err := c.BodyParser(&updatedUser); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if updatedUser.Name != nil && strings.TrimSpace(*updatedUser.Name) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "New name is empty",
		})
	}

	if updatedUser.Password != nil && strings.TrimSpace(*updatedUser.Password) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "New pass is empty",
		})
	}

	if updatedUser.Email != nil {
		pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
		matched, err := regexp.MatchString(pattern, *updatedUser.Email)
		if err != nil || !matched {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "New email not looks like email",
			})
		}
	}

	if updatedUser.Email != nil || updatedUser.Name != nil {
		var userName, userEmail string
		if updatedUser.Name != nil {
			userName = *updatedUser.Name
		}
		if updatedUser.Email != nil {
			userEmail = *updatedUser.Email
		}

		userCheck, err := u.usersService.UserCheck(userName, userEmail)
		if err != nil {
			log.Println(err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		if userCheck {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Name or email already exist",
			})
		}
	}

	err = u.usersService.UserUpdate(updatedUser.Name, updatedUser.Password, updatedUser.Email, updatedUser.ID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	foundUser, err := u.usersService.UserGet(updatedUser.ID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"UpdatedUser": foundUser,
	})
}

// UpdateRole - обновление роли (для админа)
func (u *UsersHandler) UpdateRole(c *fiber.Ctx) error {
	idStr := c.Params("user_id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error in parse uuid",
		})
	}

	var role models.RoleUpdate
	if err := c.BodyParser(&role); err != nil {
		log.Println("Error in BodyParser", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	roleApi := models.Role(role.Role)

	err = u.usersService.UpdateRole(roleApi, userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	user, err := u.usersService.UserGet(userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user": user,
	})
}

// DeleteUser - удаление пользователя
func (u *UsersHandler) DeleteUser(c *fiber.Ctx) error {
	userID, err := getUserIDFromLocals(c)
	if err != nil {
		return err
	}

	_, err = u.usersService.UserGet(userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	err = u.usersService.UserDelete(userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "cookie",
		Value:    "1",
		Path:     "/",
		MaxAge:   -1,
		HTTPOnly: false,
		Secure:   false,
	})

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "delete is complete",
	})
}

// DeleteOneUser - удаление пользователя (для админа)
func (u *UsersHandler) DeleteOneUser(c *fiber.Ctx) error {
	idStr := c.Params("user_id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error in parse uuid",
		})
	}

	_, err = u.usersService.UserGet(userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	err = u.usersService.UserDelete(userID)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "delete is complete",
	})
}
