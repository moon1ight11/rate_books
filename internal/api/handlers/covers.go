package handlers

import (
	"bytes"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"rate_books/internal/apperr"
	coversservice "rate_books/internal/services/covers-service"

	"github.com/disintegration/imaging"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type CoverHandler struct{ covers *coversservice.CoverService }

// Get возвращает метаданные обложки книги.
//
// @Summary      Обложка книги
// @Tags         Covers
// @Produce      json
// @Security     CookieAuth
// @Param        book_id  path      string  true  "UUID книги"
// @Success      200      {object}  Cover
// @Failure      400      {object}  ErrorResponse
// @Failure      404      {object}  ErrorResponse
// @Router       /api/covers/{book_id} [get]
func (h *CoverHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "book_id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный book_id", nil))
		return
	}
	c, err := h.covers.Get(r.Context(), id)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, c)
}

// Upload загружает обложку книги (только администратор).
//
// @Summary      Загрузить обложку
// @Tags         Admin
// @Accept       multipart/form-data
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string  true  "CSRF-токен"
// @Param        book_id       path    string  true  "UUID книги"
// @Param        file          formData  file  true  "Изображение обложки (JPEG/PNG)"
// @Success      200  {object}  Cover
// @Failure      400  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/covers/{book_id} [post]
func (h *CoverHandler) Upload(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "book_id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный book_id", nil))
		return
	}

	if err := r.ParseMultipartForm(5 << 20); err != nil {
		WriteErr(w, apperr.Validation("Файл слишком большой", nil))
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		WriteErr(w, apperr.Validation("Поле file обязательно", nil))
		return
	}
	defer file.Close()

	img, _, err := image.Decode(io.LimitReader(file, 5<<20))
	if err != nil {
		WriteErr(w, apperr.Validation("Невалидное изображение", nil))
		return
	}

	// ресайз: ширина 300, затем crop по центру 300×400
	resized := imaging.Resize(img, 300, 0, imaging.Lanczos)
	cropped := imaging.Fill(resized, 300, 400, imaging.Center, imaging.Lanczos)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, cropped, &jpeg.Options{Quality: 85}); err != nil {
		WriteErr(w, apperr.Internal(err))
		return
	}

	c, err := h.covers.Upload(r.Context(), id, buf.Bytes())
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, c)
}

// Delete удаляет обложку книги (только администратор).
//
// @Summary      Удалить обложку
// @Tags         Admin
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string  true  "CSRF-токен"
// @Param        book_id       path    string  true  "UUID книги"
// @Success      204
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/covers/{book_id} [delete]
func (h *CoverHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "book_id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный book_id", nil))
		return
	}
	if err := h.covers.Delete(r.Context(), id); err != nil {
		WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
