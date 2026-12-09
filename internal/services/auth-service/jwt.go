package authservice

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"rate_books/internal/apperr"
	"rate_books/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (s *AuthService) issueTokens(u *models.User) (string, string, error) {
	claims := jwt.MapClaims{
		"sub":      u.ID.String(),
		"is_admin": u.IsAdmin,
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(jwtTTL).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	jwtStr, err := tok.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", apperr.Internal(err)
	}
	csrf, err := generateCSRF()
	if err != nil {
		return "", "", apperr.Internal(err)
	}
	return jwtStr, csrf, nil
}

func (s *AuthService) ParseJWT(token string) (*jwt.MapClaims, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.jwtSecret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !parsed.Valid {
		return nil, apperr.Unauthorized("Невалидный токен")
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, apperr.Unauthorized("Невалидный токен")
	}
	return &claims, nil
}

func (s *AuthService) ValidateCSRF(headerToken, cookieToken string) error {
	if headerToken == "" || cookieToken == "" {
		return apperr.Forbidden("CSRF token missing")
	}
	if subtle.ConstantTimeCompare([]byte(headerToken), []byte(cookieToken)) != 1 {
		return apperr.Forbidden("CSRF token mismatch")
	}
	return nil
}

func generateCSRF() (string, error) {
	b := make([]byte, csrfTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
