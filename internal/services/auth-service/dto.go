package authservice

import "rate_books/internal/models"

type RegisterInput struct {
	Username        string
	Email           string
	Password        string
	ConfirmPassword string
}

type LoginInput struct {
	Email    string
	Password string
}

type ChangePasswordInput struct {
	OldPassword     string
	NewPassword     string
	ConfirmPassword string
}

type AuthResult struct {
	User      *models.User
	AccessJWT string
	CSRFToken string
}
