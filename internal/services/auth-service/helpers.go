package authservice

import (
	"rate_books/internal/apperr"
	"strings"
)

func ValidateUsername(s string) error {
	if !usernameRe.MatchString(s) {
		return apperr.Validation("Некорректный username",
			map[string]any{"username": "must be 3-50 chars [a-zA-Z0-9_]"})
	}
	return nil
}

func ValidatePassword(s string) error {
	if len(s) < 8 {
		return apperr.Validation("Слабый пароль",
			map[string]any{"password": "minimum 8 characters"})
	}
	var hasLetter, hasDigit bool
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= 'а' && r <= 'я' || r >= 'А' && r <= 'Я' {
			hasLetter = true
		}
		if r >= '0' && r <= '9' {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return apperr.Validation("Слабый пароль",
			map[string]any{"password": "must contain at least one letter and one digit"})
	}
	return nil
}

func ValidateEmail(s string) error {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 255 || !strings.Contains(s, "@") {
		return apperr.Validation("Некорректный email",
			map[string]any{"email": "must be a valid email"})
	}
	return nil
}
