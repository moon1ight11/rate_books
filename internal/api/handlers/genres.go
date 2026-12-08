package handlers

import (
	"net/http"
	"rate_books/internal/apperr"
	genresservice "rate_books/internal/services/genres-service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type GenreHandler struct{ genres *genresservice.GenreService }

// List возвращает список жанров.
//
// @Summary      Список жанров
// @Tags         Genres
// @Produce      json
// @Security     CookieAuth
// @Success      200  {object}  GenreListResponse
// @Failure      401  {object}  ErrorResponse
// @Router       /api/genres [get]
func (h *GenreHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.genres.List(r.Context())
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

type GenreRequest struct {
	Name string `json:"name" example:"Фантастика"`
}

// Create создаёт жанр.
//
// @Summary      Создать жанр
// @Tags         Genres
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string        true  "CSRF-токен"
// @Param        request       body    GenreRequest  true  "Данные жанра"
// @Success      201  {object}  Genre
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Router       /api/genres [post]
func (h *GenreHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body GenreRequest
	if err := DecodeJSON(r, &body); err != nil {
		WriteErr(w, err)
		return
	}
	g, err := h.genres.Create(r.Context(), body.Name)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, g)
}

// Update изменяет жанр (только администратор).
//
// @Summary      Обновить жанр
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string        true  "CSRF-токен"
// @Param        id            path    string        true  "UUID жанра"
// @Param        request       body    GenreRequest  true  "Данные жанра"
// @Success      200  {object}  Genre
// @Failure      400  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/genres/{id} [put]
func (h *GenreHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	var body GenreRequest
	if err := DecodeJSON(r, &body); err != nil {
		WriteErr(w, err)
		return
	}
	g, err := h.genres.Update(r.Context(), id, body.Name)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, g)
}

// Delete удаляет жанр (только администратор).
//
// @Summary      Удалить жанр
// @Tags         Admin
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string  true  "CSRF-токен"
// @Param        id            path    string  true  "UUID жанра"
// @Success      204
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/genres/{id} [delete]
func (h *GenreHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	if err := h.genres.Delete(r.Context(), id); err != nil {
		WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
