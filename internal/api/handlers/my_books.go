package handlers

import (
	"net/http"
	"rate_books/internal/api/middlewares"
	"rate_books/internal/apperr"
	"rate_books/internal/repos/users"
	userbooksservice "rate_books/internal/services/userbooks-service"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type MyBooksHandler struct {
	ub *userbooksservice.UserBookService
}

// List возвращает книги пользователя с фильтрами.
//
// @Summary      Мои книги
// @Description  Список книг текущего пользователя с фильтрацией и сортировкой.
// @Tags         MyBooks
// @Produce      json
// @Security     CookieAuth
// @Param        status             query     string  false  "Статус чтения (want_to_read/reading/read)"
// @Param        search             query     string  false  "Поиск по названию"
// @Param        sort               query     string  false  "Поле сортировки"
// @Param        genre_ids          query     string  false  "UUID жанров через запятую"
// @Param        author_id          query     string  false  "UUID автора"
// @Param        read_date_from     query     string  false  "Дата прочтения с (YYYY-MM-DD)"
// @Param        read_date_to       query     string  false  "Дата прочтения по (YYYY-MM-DD)"
// @Param        release_date_from  query     string  false  "Дата издания с (YYYY-MM-DD)"
// @Param        release_date_to    query     string  false  "Дата издания по (YYYY-MM-DD)"
// @Param        rating_from        query     int     false  "Рейтинг от"
// @Param        rating_to          query     int     false  "Рейтинг до"
// @Param        page               query     int     false  "Номер страницы"
// @Param        limit              query     int     false  "Размер страницы (1-100)"
// @Success      200                {object}  MyBooksListResponse
// @Failure      401                {object}  ErrorResponse
// @Router       /api/my-books [get]
func (h *MyBooksHandler) List(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	q := r.URL.Query()
	f := users.MyBooksFilter{UserID: u.ID, Status: q.Get("status"), Search: q.Get("search"), Sort: q.Get("sort")}
	if s := q.Get("genre_ids"); s != "" {
		for _, part := range strings.Split(s, ",") {
			if id, err := uuid.Parse(part); err == nil {
				f.GenreIDs = append(f.GenreIDs, id)
			}
		}
	}
	if s := q.Get("author_id"); s != "" {
		if id, err := uuid.Parse(s); err == nil {
			f.AuthorID = &id
		}
	}
	f.ReadDateFrom = optStr(q.Get("read_date_from"))
	f.ReadDateTo = optStr(q.Get("read_date_to"))
	f.ReleaseDateFrom = optStr(q.Get("release_date_from"))
	f.ReleaseDateTo = optStr(q.Get("release_date_to"))
	f.RatingFrom = optInt(q.Get("rating_from"))
	f.RatingTo = optInt(q.Get("rating_to"))

	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	items, total, err := h.ub.List(r.Context(), f, page, limit)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "page": max(page, 1), "limit": limitOrDefault(limit),
	})
}

// Get возвращает запись пользователя о книге.
//
// @Summary      Моя книга по id
// @Tags         MyBooks
// @Produce      json
// @Security     CookieAuth
// @Param        id   path      string  true  "UUID записи"
// @Success      200  {object}  UserBook
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/my-books/{id} [get]
func (h *MyBooksHandler) Get(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	ub, err := h.ub.Get(r.Context(), u.ID, id)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, ub)
}

type AddMyBookRequest struct {
	BookID   *string         `json:"book_id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	NewBook  *NewBookRequest `json:"new_book"`
	Status   string          `json:"status" example:"read"`
	Rating   *int            `json:"rating" example:"5"`
	ReadDate *string         `json:"read_date" example:"2024-01-01"`
	Comment  *string         `json:"comment" example:"Отличная книга"`
}

type NewBookRequest struct {
	Title       string         `json:"title" example:"Новая книга"`
	AuthorID    *string        `json:"author_id" example:"7a2c3b9e-1a2b-4c3d-8e4f-0123456789ab"`
	NewAuthor   *AuthorRequest `json:"new_author"`
	ReleaseDate *string        `json:"release_date" example:"2020-01-01"`
	GenreIDs    []string       `json:"genre_ids" example:"8b3c4b9e-1a2b-4c3d-8e4f-0123456789ab"`
}

// Add добавляет книгу в список пользователя.
//
// @Summary      Добавить книгу
// @Description  Добавляет существующую книгу (book_id) либо новую (new_book) в список пользователя.
// @Tags         MyBooks
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string            true  "CSRF-токен"
// @Param        request       body    AddMyBookRequest  true  "Данные записи"
// @Success      201  {object}  UserBook
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Router       /api/my-books [post]
func (h *MyBooksHandler) Add(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	var req AddMyBookRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteErr(w, err)
		return
	}
	in := userbooksservice.AddMyBookInput{
		Status: req.Status, Rating: req.Rating, ReadDate: req.ReadDate, Comment: req.Comment,
	}
	if req.BookID != nil {
		id, err := uuid.Parse(*req.BookID)
		if err != nil {
			WriteErr(w, apperr.Validation("Некорректный book_id", nil))
			return
		}
		in.BookID = &id
	}
	if req.NewBook != nil {
		nb := &userbooksservice.NewBookInput{Title: req.NewBook.Title, ReleaseDate: req.NewBook.ReleaseDate}
		if req.NewBook.AuthorID != nil {
			id, err := uuid.Parse(*req.NewBook.AuthorID)
			if err != nil {
				WriteErr(w, apperr.Validation("Некорректный author_id", nil))
				return
			}
			nb.AuthorID = &id
		}
		if req.NewBook.NewAuthor != nil {
			a := req.NewBook.NewAuthor.toInput()
			nb.NewAuthor = &a
		}
		gids, err := parseGenreIDs(req.NewBook.GenreIDs)
		if err != nil {
			WriteErr(w, err)
			return
		}
		nb.GenreIDs = gids
		in.NewBook = nb
	}
	ub, err := h.ub.Add(r.Context(), u.ID, in)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, ub)
}

type UpdateMyBookRequest struct {
	Status        *string `json:"status" example:"read"`
	Rating        *int    `json:"rating" example:"4"`
	ReadDate      *string `json:"read_date" example:"2024-05-01"`
	Comment       *string `json:"comment" example:"Перечитал"`
	ClearRating   bool    `json:"clear_rating" example:"false"`
	ClearReadDate bool    `json:"clear_read_date" example:"false"`
	ClearComment  bool    `json:"clear_comment" example:"false"`
}

// Update обновляет запись пользователя о книге.
//
// @Summary      Обновить мою книгу
// @Tags         MyBooks
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string               true  "CSRF-токен"
// @Param        id            path    string               true  "UUID записи"
// @Param        request       body    UpdateMyBookRequest  true  "Изменяемые поля"
// @Success      200  {object}  UserBook
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/my-books/{id} [put]
func (h *MyBooksHandler) Update(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	var req UpdateMyBookRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteErr(w, err)
		return
	}

	ub, err := h.ub.Update(r.Context(), u.ID, id, userbooksservice.UpdateMyBookInput{
		Status: req.Status, Rating: req.Rating, ReadDate: req.ReadDate, Comment: req.Comment,
		ClearRating: req.ClearRating, ClearReadDate: req.ClearReadDate, ClearComment: req.ClearComment,
	})
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, ub)
}

// Delete удаляет запись пользователя о книге.
//
// @Summary      Удалить мою книгу
// @Tags         MyBooks
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string  true  "CSRF-токен"
// @Param        id            path    string  true  "UUID записи"
// @Success      204
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/my-books/{id} [delete]
func (h *MyBooksHandler) Delete(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	if err := h.ub.Delete(r.Context(), u.ID, id); err != nil {
		WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Stats возвращает статистику чтения пользователя.
//
// @Summary      Моя статистика
// @Tags         MyBooks
// @Produce      json
// @Security     CookieAuth
// @Success      200  {object}  MyStats
// @Failure      401  {object}  ErrorResponse
// @Router       /api/my-books/stats [get]
func (h *MyBooksHandler) Stats(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	s, err := h.ub.Stats(r.Context(), u.ID)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, s)
}

func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
func optInt(s string) *int {
	if s == "" {
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &n
}
