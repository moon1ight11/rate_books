package jwt

import (
	"rate_books/internal/api/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenService interface {
	GenerateToken(userId uuid.UUID, userName string, userEmail string, userRole models.Role) (string, error)
	ParseToken(token string, claims *Claims) (*jwt.Token, error)
}
