package jwt

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"rate_books/internal/api/models"
)

type TokenService interface {
	GenerateToken(userId uuid.UUID, userName string, userEmail string, userRole models.Role) (string, error)
	ParseToken(token string, claims *Claims) (*jwt.Token, error)
}
