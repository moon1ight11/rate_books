package usersservice

import (
	"context"
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	authservice "rate_books/internal/services/auth-service"
	errorsservice "rate_books/internal/services/errors-service"
	"rate_books/internal/services/shared"
	"rate_books/pkg/logger"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) GetMe(ctx context.Context, id uuid.UUID) (*models.User, error) {
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	return u, nil
}

func (s *UserService) UpdateMe(ctx context.Context, id uuid.UUID, in UpdateProfileInput) (*models.User, error) {
	if in.Username == nil && in.Email == nil && in.BirthDate == nil {
		return nil, apperr.Validation("Нет полей для обновления", nil)
	}
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, errorsservice.MapDBError(err, nil)
	}
	if in.Username != nil {
		if err := authservice.ValidateUsername(*in.Username); err != nil {
			return nil, err
		}
		u.Username = *in.Username
	}
	if in.Email != nil {
		if err := authservice.ValidateEmail(*in.Email); err != nil {
			return nil, err
		}
		u.Email = *in.Email
	}
	if in.BirthDate != nil {
		if *in.BirthDate == "" {
			u.BirthDate = nil
		} else {
			t, err := shared.ParseDate(*in.BirthDate)
			if err != nil {
				return nil, apperr.Validation("Некорректная дата",
					map[string]any{"birth_date": "YYYY-MM-DD"})
			}
			u.BirthDate = &t
		}
	}
	if err := s.users.Update(ctx, u); err != nil {
		return nil, errorsservice.MapDBError(err, map[string]string{
			"users_email_key":    "Email уже занят",
			"users_username_key": "Username уже занят",
		})
	}
	logger.With("component", "users").Info("profile updated", "user_id", id.String())
	return u, nil
}

func (s *UserService) DeleteMe(ctx context.Context, id uuid.UUID, password string) error {
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		return errorsservice.MapDBError(err, nil)
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return apperr.Unauthorized("Неверный пароль")
	}
	if err := s.users.Delete(ctx, id); err != nil {
		return apperr.Internal(err)
	}
	logger.With("component", "users").Info("account deleted", "user_id", id.String())
	return nil
}

func (s *UserService) List(ctx context.Context, search string, page, limit int) ([]*models.User, int, error) {
	page, limit = shared.NormalizePage(page, limit)
	return s.users.List(ctx, search, page, limit)
}

func (s *UserService) AdminDelete(ctx context.Context, adminID, targetID uuid.UUID) error {
	if adminID == targetID {
		return apperr.Validation("Нельзя удалить самого себя", nil)
	}
	if _, err := s.users.GetByID(ctx, targetID); err != nil {
		return errorsservice.MapDBError(err, nil)
	}
	if err := s.users.Delete(ctx, targetID); err != nil {
		return apperr.Internal(err)
	}
	logger.With("component", "users").Info("user deleted by admin",
		"admin_id", adminID.String(), "target_id", targetID.String())
	return nil
}
