package handlers

import (
	"bytes"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"rate_books/internal/api/middlewares"
	"rate_books/internal/apperr"
	authorsservice "rate_books/internal/services/authors-service"
	"strconv"

	"github.com/disintegration/imaging"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type AuthorHandler struct{ authors *authorsservice.AuthorService }

// AuthorRequest — данные создания/обновления автора.
type AuthorRequest struct {
	FirstName  string  `json:"first_name" example:"Лев"`
	LastName   string  `json:"last_name" example:"Толстой"`
	MiddleName *string `json:"middle_name" example:"Николаевич"`
	BirthDate  *string `json:"birth_date" example:"1828-09-09"`
	Country    *string `json:"country" example:"Россия"`
	Bio        *string `json:"bio" example:"Русский писатель"`
}

func (b AuthorRequest) toInput() authorsservice.CreateAuthorInput {
	return authorsservice.CreateAuthorInput{
		FirstName: b.FirstName, LastName: b.LastName, MiddleName: b.MiddleName,
		BirthDate: b.BirthDate, Country: b.Country, Bio: b.Bio,
	}
}

// List возвращает страницу авторов.
//
// @Summary      Список авторов
// @Tags         Authors
// @Produce      json
// @Security     CookieAuth
// @Param        search  query     string  false  "Поиск по имени/фамилии"
// @Param        page    query     int     false  "Номер страницы"
// @Param        limit   query     int     false  "Размер страницы (1-100)"
// @Success      200     {object}  AuthorListResponse
// @Failure      401     {object}  ErrorResponse
// @Router       /api/authors [get]
func (h *AuthorHandler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, total, err := h.authors.List(r.Context(), r.URL.Query().Get("search"), page, limit)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, AuthorListResponse{
		Items: items, Total: total, Page: max(page, 1), Limit: limitOrDefault(limit),
	})
}

// Create создаёт автора.
//
// @Summary      Создать автора
// @Tags         Authors
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string         true  "CSRF-токен"
// @Param        request       body    AuthorRequest  true  "Данные автора"
// @Success      201  {object}  AuthorResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Router       /api/authors [post]
func (h *AuthorHandler) Create(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	var body AuthorRequest
	if err := DecodeJSON(r, &body); err != nil {
		WriteErr(w, err)
		return
	}
	a, err := h.authors.Create(r.Context(), u.ID, body.toInput())
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, AuthorResponse{Author: *a})
}

// Get возвращает автора по идентификатору.
//
// @Summary      Автор по id
// @Tags         Authors
// @Produce      json
// @Security     CookieAuth
// @Param        id   path      string  true  "UUID автора"
// @Success      200  {object}  AuthorResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/authors/{id} [get]
func (h *AuthorHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	a, err := h.authors.Get(r.Context(), id)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, AuthorResponse{Author: *a})
}

// Update обновляет автора (только администратор).
//
// @Summary      Обновить автора
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string         true  "CSRF-токен"
// @Param        id            path    string         true  "UUID автора"
// @Param        request       body    AuthorRequest  true  "Данные автора"
// @Success      200  {object}  AuthorResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/authors/{id} [put]
func (h *AuthorHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	var body AuthorRequest
	if err := DecodeJSON(r, &body); err != nil {
		WriteErr(w, err)
		return
	}
	a, err := h.authors.Update(r.Context(), id, body.toInput())
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, AuthorResponse{Author: *a})
}

// Delete мягко удаляет автора и связанные книги (только администратор).
//
// @Summary      Удалить автора
// @Tags         Admin
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string  true  "CSRF-токен"
// @Param        id            path    string  true  "UUID автора"
// @Success      204
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/authors/{id} [delete]
func (h *AuthorHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	if err := h.authors.Delete(r.Context(), id); err != nil {
		WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UploadPhoto загружает фото автора (только администратор).
//
// @Summary      Загрузить фото автора
// @Tags         Admin
// @Accept       multipart/form-data
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header    string  true  "CSRF-токен"
// @Param        id            path      string  true  "UUID автора"
// @Param        file          formData  file    true  "Изображение (JPEG/PNG)"
// @Success      200  {object}  AuthorResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/authors/{id}/photo [post]
func (h *AuthorHandler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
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

	square := imaging.Fill(imaging.Resize(img, 400, 0, imaging.Lanczos), 400, 400, imaging.Center, imaging.Lanczos)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, square, &jpeg.Options{Quality: 85}); err != nil {
		WriteErr(w, apperr.Internal(err))
		return
	}

	a, err := h.authors.UploadPhoto(r.Context(), id, buf.Bytes())
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, AuthorResponse{Author: *a})
}

// DeletePhoto удаляет фото автора (только администратор).
//
// @Summary      Удалить фото автора
// @Tags         Admin
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string  true  "CSRF-токен"
// @Param        id            path    string  true  "UUID автора"
// @Success      200  {object}  AuthorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/authors/{id}/photo [delete]
func (h *AuthorHandler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	a, err := h.authors.DeletePhoto(r.Context(), id)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, AuthorResponse{Author: *a})
}

// MergeRequest — идентификаторы авторов для слияния.
type MergeRequest struct {
	PrimaryAuthorID   string `json:"primary_author_id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	DuplicateAuthorID string `json:"duplicate_author_id" example:"7a2c3b9e-1a2b-4c3d-8e4f-0123456789ab"`
}

// Merge объединяет автора-дубликат с основным (только администратор).
//
// @Summary      Слияние авторов
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string        true  "CSRF-токен"
// @Param        request       body    MergeRequest  true  "Авторы для слияния"
// @Success      200  {object}  MergeResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Router       /api/authors/merge [post]
func (h *AuthorHandler) Merge(w http.ResponseWriter, r *http.Request) {
	var body MergeRequest
	if err := DecodeJSON(r, &body); err != nil {
		WriteErr(w, err)
		return
	}
	p, err := uuid.Parse(body.PrimaryAuthorID)
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный primary_author_id", nil))
		return
	}
	d, err := uuid.Parse(body.DuplicateAuthorID)
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный duplicate_author_id", nil))
		return
	}
	res, err := h.authors.Merge(r.Context(), authorsservice.MergeInput{PrimaryID: p, DuplicateID: d})
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, MergeResponse{
		Message:         "Авторы объединены",
		PrimaryAuthorID: res.PrimaryAuthorID,
		BooksMoved:      res.BooksMoved,
		BooksMerged:     res.BooksMerged,
	})
}

// ListBooks возвращает книги автора.
//
// @Summary      Книги автора
// @Tags         Authors
// @Produce      json
// @Security     CookieAuth
// @Param        id     path      string  true   "UUID автора"
// @Param        page   query     int     false  "Номер страницы"
// @Param        limit  query     int     false  "Размер страницы (1-100)"
// @Success      200    {object}  BookListResponse
// @Failure      400    {object}  ErrorResponse
// @Failure      404    {object}  ErrorResponse
// @Router       /api/authors/{id}/books [get]
func (h *AuthorHandler) ListBooks(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, total, err := h.authors.ListBooks(r.Context(), id, page, limit)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, BookListResponse{
		Items: items, Total: total, Page: max(page, 1), Limit: limitOrDefault(limit),
	})
}
