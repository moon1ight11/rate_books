package users

import (
	"github.com/google/uuid"
	"rate_books/internal/storage/repos/models"
)

type GetUser struct {
	Id    uuid.UUID
	Name  string
	Email string
	Pass  string
	Role  models.Role
}
