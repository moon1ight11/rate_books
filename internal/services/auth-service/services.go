package authservice

import (
	"context"
	"errors"
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	"rate_books/internal/repos/db"
	errors_service "rate_books/internal/services/errors-service"
	"rate_books/pkg/logger"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*AuthResult, error) {
	if err := ValidateUsername(in.Username); err != nil {
		return nil, err
	}
	if err := ValidateEmail(in.Email); err != nil {
		return nil, err
	}
	if err := ValidatePassword(in.Password); err != nil {
		return nil, err
	}
	if in.Password != in.ConfirmPassword {
		return nil, apperr.Validation("Пароли не совпадают",
			map[string]any{"confirm_password": "must match password"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcryptCost)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	u := &models.User{
		ID:           uuid.New(),
		Username:     strings.ToLower(strings.TrimSpace(in.Username)),
		Email:        strings.ToLower(strings.TrimSpace(in.Email)),
		PasswordHash: string(hash),
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, errors_service.MapDBError(err, map[string]string{
			"users_email_key":    "Email уже занят",
			"users_username_key": "Username уже занят",
		})
	}

	jwtStr, csrf, err := s.issueTokens(u)
	if err != nil {
		return nil, err
	}
	logger.With("component", "auth").Info("user registered", "user_id", u.ID.String())
	return &AuthResult{User: u, AccessJWT: jwtStr, CSRFToken: csrf}, nil
}

func (s *AuthService) Login(ctx context.Context, in LoginInput) (*AuthResult, error) {
	u, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(in.Email)))
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return nil, apperr.Unauthorized("Неверный email или пароль")
		}
		return nil, apperr.Internal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)); err != nil {
		logger.With("component", "auth").Warn("login failed", "email", in.Email)
		return nil, apperr.Unauthorized("Неверный email или пароль")
	}
	jwtStr, csrf, err := s.issueTokens(u)
	if err != nil {
		return nil, err
	}
	logger.With("component", "auth").Info("user logged in", "user_id", u.ID.String())
	return &AuthResult{User: u, AccessJWT: jwtStr, CSRFToken: csrf}, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, in ChangePasswordInput) error {
	if err := ValidatePassword(in.NewPassword); err != nil {
		return err
	}
	if in.NewPassword != in.ConfirmPassword {
		return apperr.Validation("Пароли не совпадают",
			map[string]any{"confirm_password": "must match"})
	}
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return errors_service.MapDBError(err, nil)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.OldPassword)); err != nil {
		return apperr.Unauthorized("Старый пароль неверен")
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcryptCost)
	if err != nil {
		return apperr.Internal(err)
	}
	if err := s.users.UpdatePasswordHash(ctx, userID, string(newHash)); err != nil {
		return apperr.Internal(err)
	}
	logger.With("component", "auth").Info("password changed", "user_id", userID.String())
	return nil
}
