package handlers

import (
	"net/http"
	"rate_books/internal/api/middlewares"
	"rate_books/internal/apperr"
	"rate_books/internal/repos/books"
	booksservice "rate_books/internal/services/books-service"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type BookHandler struct{ books *booksservice.BookService }

type BookRequest struct {
	Title       string   `json:"title" example:"Война и мир"`
	AuthorID    string   `json:"author_id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	ReleaseDate *string  `json:"release_date" example:"1869-01-01"`
	GenreIDs    []string `json:"genre_ids" example:"7a2c3b9e-1a2b-4c3d-8e4f-0123456789ab"`
}

func parseGenreIDs(ids []string) ([]uuid.UUID, error) {
	out := make([]uuid.UUID, 0, len(ids))
	for _, s := range ids {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, apperr.Validation("Некорректный genre_id", nil)
		}
		out = append(out, id)
	}
	return out, nil
}

// List возвращает страницу книг.
//
// @Summary      Список книг
// @Tags         Books
// @Produce      json
// @Security     CookieAuth
// @Param        search     query     string  false  "Поиск по названию"
// @Param        author_id  query     string  false  "UUID автора"
// @Param        genre_id   query     string  false  "UUID жанра"
// @Param        scope      query     string  false  "all — все книги (только для админа)"
// @Param        page       query     int     false  "Номер страницы"
// @Param        limit      query     int     false  "Размер страницы (1-100)"
// @Success      200        {object}  BookListResponse
// @Failure      401        {object}  ErrorResponse
// @Router       /api/books [get]
func (h *BookHandler) List(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	f := books.BookFilter{Search: r.URL.Query().Get("search")}
	if s := r.URL.Query().Get("author_id"); s != "" {
		id, err := uuid.Parse(s)
		if err == nil {
			f.AuthorID = &id
		}
	}
	if s := r.URL.Query().Get("genre_id"); s != "" {
		id, err := uuid.Parse(s)
		if err == nil {
			f.GenreID = &id
		}
	}
	if r.URL.Query().Get("scope") == "all" && u.IsAdmin {
		f.ScopeAll = true
	} else if !u.IsAdmin {
		f.VisibleToUserID = &u.ID
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, total, err := h.books.List(r.Context(), f, page, limit)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "page": max(page, 1), "limit": limitOrDefault(limit),
	})
}

// Create создаёт книгу.
//
// @Summary      Создать книгу
// @Tags         Books
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string       true  "CSRF-токен"
// @Param        request       body    BookRequest  true  "Данные книги"
// @Success      201  {object}  Book
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Router       /api/books [post]
func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	var body BookRequest
	if err := DecodeJSON(r, &body); err != nil {
		WriteErr(w, err)
		return
	}
	aid, err := uuid.Parse(body.AuthorID)
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный author_id", nil))
		return
	}
	gids, err := parseGenreIDs(body.GenreIDs)
	if err != nil {
		WriteErr(w, err)
		return
	}
	b, err := h.books.Create(r.Context(), u.ID, booksservice.CreateBookInput{
		Title: body.Title, AuthorID: aid, ReleaseDate: body.ReleaseDate, GenreIDs: gids,
	})
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, b)
}

// Get возвращает книгу по идентификатору.
//
// @Summary      Книга по id
// @Tags         Books
// @Produce      json
// @Security     CookieAuth
// @Param        id   path      string  true  "UUID книги"
// @Success      200  {object}  Book
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/books/{id} [get]
func (h *BookHandler) Get(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	b, err := h.books.Get(r.Context(), id, u.ID, u.IsAdmin)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, b)
}

// Update обновляет книгу (только администратор).
//
// @Summary      Обновить книгу
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string       true  "CSRF-токен"
// @Param        id            path    string       true  "UUID книги"
// @Param        request       body    BookRequest  true  "Данные книги"
// @Success      200  {object}  Book
// @Failure      400  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/books/{id} [put]
func (h *BookHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	var body BookRequest
	if err := DecodeJSON(r, &body); err != nil {
		WriteErr(w, err)
		return
	}
	in := booksservice.UpdateBookInput{ReleaseDate: body.ReleaseDate}
	if body.Title != "" {
		in.Title = &body.Title
	}
	if body.AuthorID != "" {
		aid, err := uuid.Parse(body.AuthorID)
		if err != nil {
			WriteErr(w, apperr.Validation("Некорректный author_id", nil))
			return
		}
		in.AuthorID = &aid
	}
	if body.GenreIDs != nil {
		gids, err := parseGenreIDs(body.GenreIDs)
		if err != nil {
			WriteErr(w, err)
			return
		}
		in.GenreIDs = gids
	}
	b, err := h.books.Update(r.Context(), id, in)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, b)
}

// Delete мягко удаляет книгу (только администратор).
//
// @Summary      Удалить книгу
// @Tags         Admin
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string  true  "CSRF-токен"
// @Param        id            path    string  true  "UUID книги"
// @Success      204
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/books/{id} [delete]
func (h *BookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	if err := h.books.Delete(r.Context(), id); err != nil {
		WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
