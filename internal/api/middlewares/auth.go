package middlewares

import (
	"net/http"
	"rate_books/internal/apperr"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTProvider interface {
	ParseJWT(token string) (*jwt.MapClaims, error)
}

func Auth(jwt JWTProvider) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("access_token")
			if err != nil || cookie.Value == "" {
				next.ServeHTTP(w, r)
				return
			}
			claims, err := jwt.ParseJWT(cookie.Value)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			sub, _ := (*claims)["sub"].(string)
			id, err := uuid.Parse(sub)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			isAdmin, _ := (*claims)["is_admin"].(bool)
			ctx := WithUser(r.Context(), AuthUser{ID: id, IsAdmin: isAdmin})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserFromCtx(r.Context()); !ok {
			WriteError(w, apperr.Unauthorized("Не авторизован"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := UserFromCtx(r.Context())
		if !ok {
			WriteError(w, apperr.Unauthorized("Не авторизован"))
			return
		}
		if !u.IsAdmin {
			WriteError(w, apperr.Forbidden("Нет прав"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
