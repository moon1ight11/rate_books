package bookhandlers

import (
	"net/http"
	"rate_books/internal/api/handlers/helpers"
	"rate_books/internal/api/middlewares"
	"rate_books/internal/apperr"
	"rate_books/internal/repos/books"
	booksservice "rate_books/internal/services/books-service"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// List возвращает страницу книг.
//
// @Summary      Список книг
// @Tags         Books
// @Produce      json
// @Security     CookieAuth
// @Param        search     query     string  false  "Поиск по названию"
// @Param        author_id  query     string  false  "UUID автора"
// @Param        genre_id   query     string  false  "UUID жанра"
// @Param        page       query     int     false  "Номер страницы"
// @Param        limit      query     int     false  "Размер страницы (1-100)"
// @Success      200        {object}  BookListResponse
// @Failure      401        {object}  ErrorResponse
// @Router       /api/books [get]
func (h *BookHandler) List(w http.ResponseWriter, r *http.Request) {
	f := books.BookFilter{Search: r.URL.Query().Get("search"), ScopeAll: true}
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
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, total, err := h.Books.List(r.Context(), f, page, limit)
	if err != nil {
		helpers.WriteErr(w, err)
		return
	}
	helpers.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "page": max(page, 1), "limit": helpers.LimitOrDefault(limit),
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
	if err := helpers.DecodeJSON(r, &body); err != nil {
		helpers.WriteErr(w, err)
		return
	}
	aid, err := uuid.Parse(body.AuthorID)
	if err != nil {
		helpers.WriteErr(w, apperr.Validation("Некорректный author_id", nil))
		return
	}
	gids, err := ParseGenreIDs(body.GenreIDs)
	if err != nil {
		helpers.WriteErr(w, err)
		return
	}
	b, err := h.Books.Create(r.Context(), u.ID, booksservice.CreateBookInput{
		Title: body.Title, AuthorID: aid, ReleaseDate: body.ReleaseDate, GenreIDs: gids,
	})
	if err != nil {
		helpers.WriteErr(w, err)
		return
	}
	helpers.WriteJSON(w, http.StatusCreated, b)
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
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		helpers.WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	b, err := h.Books.Get(r.Context(), id)
	if err != nil {
		helpers.WriteErr(w, err)
		return
	}
	helpers.WriteJSON(w, http.StatusOK, b)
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
		helpers.WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	var body BookRequest
	if err := helpers.DecodeJSON(r, &body); err != nil {
		helpers.WriteErr(w, err)
		return
	}
	in := booksservice.UpdateBookInput{ReleaseDate: body.ReleaseDate}
	if body.Title != "" {
		in.Title = &body.Title
	}
	if body.AuthorID != "" {
		aid, err := uuid.Parse(body.AuthorID)
		if err != nil {
			helpers.WriteErr(w, apperr.Validation("Некорректный author_id", nil))
			return
		}
		in.AuthorID = &aid
	}
	if body.GenreIDs != nil {
		gids, err := ParseGenreIDs(body.GenreIDs)
		if err != nil {
			helpers.WriteErr(w, err)
			return
		}
		in.GenreIDs = gids
	}
	b, err := h.Books.Update(r.Context(), id, in)
	if err != nil {
		helpers.WriteErr(w, err)
		return
	}
	helpers.WriteJSON(w, http.StatusOK, b)
}

// MergeBooks объединяет книгу-дубликат с основной (только администратор).
//
// @Summary      Слияние книг
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string             true  "CSRF-токен"
// @Param        request       body    MergeBooksRequest  true  "Книги для слияния"
// @Success      200  {object}  MergeBooksResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/books/merge [post]
func (h *BookHandler) MergeBooks(w http.ResponseWriter, r *http.Request) {
	var body MergeBooksRequest
	if err := helpers.DecodeJSON(r, &body); err != nil {
		helpers.WriteErr(w, err)
		return
	}
	p, err := uuid.Parse(body.PrimaryBookID)
	if err != nil {
		helpers.WriteErr(w, apperr.Validation("Некорректный primary_book_id", nil))
		return
	}
	d, err := uuid.Parse(body.DuplicateBookID)
	if err != nil {
		helpers.WriteErr(w, apperr.Validation("Некорректный duplicate_book_id", nil))
		return
	}
	res, err := h.Books.Merge(r.Context(), booksservice.MergeBooksInput{PrimaryID: p, DuplicateID: d})
	if err != nil {
		helpers.WriteErr(w, err)
		return
	}
	helpers.WriteJSON(w, http.StatusOK, MergeBooksResponse{
		Message:       "Книги объединены",
		PrimaryBookID: res.PrimaryBookID,
	})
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
		helpers.WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	if err := h.Books.Delete(r.Context(), id); err != nil {
		helpers.WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
