package middlewares

import (
	"net/http"
	"rate_books/internal/apperr"
	"rate_books/pkg/logger"
)

func CSRF(exempt func(string) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
				return
			}
			if exempt != nil && exempt(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			header := r.Header.Get("X-CSRF-Token")
			cookie, err := r.Cookie("csrf_token")
			if err != nil || cookie.Value == "" || header == "" || header != cookie.Value {
				logger.With("component", "csrf").Warn("csrf mismatch",
					"path", r.URL.Path)
				WriteError(w, apperr.Forbidden("CSRF token mismatch"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
