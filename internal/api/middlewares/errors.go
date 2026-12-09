package middlewares

import (
	"encoding/json"
	"net/http"
	"rate_books/internal/apperr"
	"rate_books/pkg/logger"
)

func WriteError(w http.ResponseWriter, err error) {
	if ae, ok := apperr.AsAppError(err); ok {
		WriteJSON(w, ae.HTTPStatus, map[string]any{"error": ae})
		return
	}
	logger.With("component", "http").Error("unhandled error", "err", err.Error())
	ae := apperr.Internal(err)
	WriteJSON(w, ae.HTTPStatus, map[string]any{"error": ae})
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
