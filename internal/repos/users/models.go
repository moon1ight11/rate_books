package users

import (
	"github.com/google/uuid"
	"rate_books/internal/repos/models"
)

type GetUser struct {
	Id       uuid.UUID
	Name     string
	Email    string
	Password string
	Role     models.Role
}
