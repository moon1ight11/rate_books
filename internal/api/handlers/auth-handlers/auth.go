package authhandlers

import (
	authservice "rate_books/internal/services/auth-service"
)

type AuthHandler struct {
	Auth *authservice.AuthService
}
