package jwt

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"rate_books/internal/api/models"
)

type Claims struct {
	UserId    *uuid.UUID  `json:"user_id"`
	UserName  string      `json:"name"`
	UserEmail string      `json:"email"`
	Role      models.Role `json:"role"`
	jwt.RegisteredClaims
}
