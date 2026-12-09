package authhandlers

import (
	"net/http"
	"rate_books/internal/api/handlers/models"
	authservice "rate_books/internal/services/auth-service"
)

func authUserInfo(res *authservice.AuthResult) models.AuthUserInfo {
	return models.AuthUserInfo{
		ID:       res.User.ID,
		Username: res.User.Username,
		Email:    res.User.Email,
		IsAdmin:  res.User.IsAdmin,
	}
}

func setAuthCookies(w http.ResponseWriter, jwtStr, csrf string) {
	http.SetCookie(w, &http.Cookie{
		Name: "access_token", Value: jwtStr, Path: "/", MaxAge: 86400,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name: "csrf_token", Value: csrf, Path: "/", MaxAge: 86400,
		HttpOnly: false, SameSite: http.SameSiteLaxMode,
	})
}

func clearAuthCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "access_token", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	http.SetCookie(w, &http.Cookie{Name: "csrf_token", Value: "", Path: "/", MaxAge: -1})
}
