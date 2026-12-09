package middlewares

import (
	"net/http"
	"rate_books/pkg/logger"
	"time"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		dur := time.Since(start).Milliseconds()

		userID := ""
		if u, ok := UserFromCtx(r.Context()); ok {
			userID = u.ID.String()
		}

		fields := []any{
			"request_id", RequestIDFromCtx(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration_ms", dur,
			"ip", r.RemoteAddr,
		}
		if userID != "" {
			fields = append(fields, "user_id", userID)
		}

		switch {
		case sw.status >= 500:
			logger.With("component", "http").Error("request", fields...)
		case sw.status >= 400:
			logger.With("component", "http").Warn("request", fields...)
		default:
			logger.With("component", "http").Info("request", fields...)
		}
	})
}
