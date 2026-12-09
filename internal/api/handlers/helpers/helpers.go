package helpers

import (
	"encoding/json"
	"net/http"
	"rate_books/internal/api/middlewares"
	"rate_books/internal/apperr"
	"rate_books/internal/services/shared"
)

func DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperr.Validation("Некорректный JSON", nil)
	}
	return nil
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	middlewares.WriteJSON(w, status, v)
}

func WriteErr(w http.ResponseWriter, err error) {
	middlewares.WriteError(w, err)
}


func LimitOrDefault(limit int) int {
	_, l := shared.NormalizePage(1, limit)
	return l
}