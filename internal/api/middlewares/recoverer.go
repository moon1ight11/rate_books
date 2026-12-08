package middlewares

import (
	"errors"
	"net/http"
	"runtime/debug"

	"rate_books/internal/apperr"
	"rate_books/pkg/logger"
)

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.With("component", "recoverer").Error("panic recovered",
					"request_id", RequestIDFromCtx(r.Context()),
					"panic", rec,
					"stack", string(debug.Stack()))
				WriteError(w, apperr.Internal(errors.New("panic")))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
