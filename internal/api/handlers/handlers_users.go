package handlers

import (
	"context"
	"regexp"
	"strings"
	"time"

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

func (u *UsersHandler) CreateAdmin(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	var user models.UserRegister
	if err := c.BodyParser(&user); err != nil {
		u.logger.Error("Error in CreateAdmin", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	if strings.TrimSpace(user.Name) == "" {
		u.logger.Error("Error in CreateAdmin", "error", "Name is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name is empty",
		})
	}
	if strings.TrimSpace(user.Email) == "" {
		u.logger.Error("Error in CreateAdmin", "error", "Email is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email is empty",
		})
	}
	if strings.TrimSpace(user.Password) == "" {
		u.logger.Error("Error in CreateAdmin", "error", "Password is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Password is empty",
		})
	}

	exist, err := u.usersService.UserCheck(ctx, user.Email, user.Name)
	if err != nil {
		u.logger.Error("Error in CreateAdmin", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}
	if exist {
		u.logger.Error("Error in CreateAdmin", "error", "Name or email already exist")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name or email already exist",
		})
	}

	userId, err := u.usersService.CreateAdmin(ctx, user)
	if err != nil {
		u.logger.Error("Error in CreateAdmin", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	u.logger.Info("Admin created", "admin", userId)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user_id": userId,
	})
}

func (u *UsersHandler) GetUser(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	userID, err := getUserIDFromLocals(c)
	if err != nil {
		u.logger.Error("Error in GetUser", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	user, err := u.usersService.UserGet(ctx, userID)
	if err != nil {
		u.logger.Error("Error in GetUser", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user": user,
	})
}

func (u *UsersHandler) GetOneUser(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	idStr := c.Params("user_id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		u.logger.Error("Error in GetOneUser", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	user, err := u.usersService.UserGet(ctx, userID)
	if err != nil {
		u.logger.Error("Error in GetOneUser", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user": user,
	})
}

func (u *UsersHandler) GetAllUsers(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	role := models.Role(c.Query("role"))

	users, err := u.usersService.UsersByRoleGet(ctx, role)
	if err != nil {
		u.logger.Error("Error in GetAllUsers", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"users": users,
	})
}

func (u *UsersHandler) UpdateUser(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	userID, err := getUserIDFromLocals(c)
	if err != nil {
		u.logger.Error("Error in UpdateUser", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var updatedUser models.UserUpdate
	updatedUser.ID = userID

	if err := c.BodyParser(&updatedUser); err != nil {
		u.logger.Error("Error in UpdateUser", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	if updatedUser.Name != nil && strings.TrimSpace(*updatedUser.Name) == "" {
		u.logger.Error("Error in UpdateUser", "error", "New name is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "New name is empty",
		})
	}
	if updatedUser.Password != nil && strings.TrimSpace(*updatedUser.Password) == "" {
		u.logger.Error("Error in UpdateUser", "error", "New pass is empty")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "New pass is empty",
		})
	}
	if updatedUser.Email != nil {
		pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
		matched, err := regexp.MatchString(pattern, *updatedUser.Email)
		if err != nil || !matched {
			u.logger.Error("Error in UpdateUser", "error", "New email not looks like email")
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

		userCheck, err := u.usersService.UserCheck(ctx, userEmail, userName)
		if err != nil {
			u.logger.Error("Error in UpdateUser", "error", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "internal error",
			})
		}
		if userCheck {
			u.logger.Error("Error in UpdateUser", "error", "Name or email already exist")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Name or email already exist",
			})
		}
	}

	err = u.usersService.UserUpdate(ctx, updatedUser.Name, updatedUser.Password, updatedUser.Email, updatedUser.ID)
	if err != nil {
		u.logger.Error("Error in UpdateUser", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	foundUser, err := u.usersService.UserGet(ctx, updatedUser.ID)
	if err != nil {
		u.logger.Error("Error in UpdateUser", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	u.logger.Info("User updated", "user", foundUser.Id)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"UpdatedUser": foundUser,
	})
}

func (u *UsersHandler) UpdateRole(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	idStr := c.Params("user_id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		u.logger.Error("Error in UpdateRole", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	var role models.RoleUpdate
	if err := c.BodyParser(&role); err != nil {
		u.logger.Error("Error in UpdateRole", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	roleApi := models.Role(role.Role)

	err = u.usersService.UpdateRole(ctx, roleApi, userID)
	if err != nil {
		u.logger.Error("Error in UpdateRole", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	user, err := u.usersService.UserGet(ctx, userID)
	if err != nil {
		u.logger.Error("Error in UpdateRole", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	u.logger.Info("User updated", "user", user.Id)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user": user,
	})
}

func (u *UsersHandler) DeleteUser(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	userID, err := getUserIDFromLocals(c)
	if err != nil {
		u.logger.Error("Error in DeleteUser", "error", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	_, err = u.usersService.UserGet(ctx, userID)
	if err != nil {
		u.logger.Error("Error in DeleteUser", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	err = u.usersService.UserDelete(ctx, userID)
	if err != nil {
		u.logger.Error("Error in DeleteUser", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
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

	u.logger.Info("User deleted", "user", userID)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "delete is complete",
	})
}

func (u *UsersHandler) DeleteOneUser(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	idStr := c.Params("user_id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		u.logger.Error("Error in DeleteOneUser", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	_, err = u.usersService.UserGet(ctx, userID)
	if err != nil {
		u.logger.Error("Error in DeleteOneUser", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	err = u.usersService.UserDelete(ctx, userID)
	if err != nil {
		u.logger.Error("Error in DeleteOneUser", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal error",
		})
	}

	u.logger.Info("User deleted", "user", userID)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "delete is complete",
	})
}
