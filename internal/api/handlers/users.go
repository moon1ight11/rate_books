package handlers

import (
	"net/http"
	"rate_books/internal/api/middlewares"
	"rate_books/internal/apperr"
	usersservice "rate_books/internal/services/users-service"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type UserHandler struct{ users *usersservice.UserService }

// UpdateMeRequest — поля профиля для обновления.
type UpdateMeRequest struct {
	Username  *string `json:"username" example:"reader"`
	Email     *string `json:"email" example:"reader@example.com"`
	BirthDate *string `json:"birth_date" example:"1990-01-01"`
}

// DeleteMeRequest — подтверждение удаления аккаунта паролем.
type DeleteMeRequest struct {
	Password string `json:"password" example:"secret123"`
}

// GetMe возвращает профиль текущего пользователя.
//
// @Summary      Профиль текущего пользователя
// @Tags         Users
// @Produce      json
// @Security     CookieAuth
// @Success      200  {object}  User
// @Failure      401  {object}  ErrorResponse
// @Router       /api/users/me [get]
func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	user, err := h.users.GetMe(r.Context(), u.ID)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, user)
}

// UpdateMe обновляет профиль текущего пользователя.
//
// @Summary      Обновить профиль
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string           true  "CSRF-токен"
// @Param        request       body    UpdateMeRequest  true  "Новые поля профиля"
// @Success      200  {object}  User
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      409  {object}  ErrorResponse
// @Router       /api/users/me [put]
func (h *UserHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	var req UpdateMeRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteErr(w, err)
		return
	}
	user, err := h.users.UpdateMe(r.Context(), u.ID, usersservice.UpdateProfileInput{
		Username: req.Username, Email: req.Email, BirthDate: req.BirthDate,
	})
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, user)
}

// DeleteMe удаляет аккаунт текущего пользователя.
//
// @Summary      Удалить аккаунт
// @Tags         Users
// @Accept       json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string           true  "CSRF-токен"
// @Param        request       body    DeleteMeRequest  true  "Подтверждение паролем"
// @Success      204
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Router       /api/users/me [delete]
func (h *UserHandler) DeleteMe(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	var req DeleteMeRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteErr(w, err)
		return
	}
	if err := h.users.DeleteMe(r.Context(), u.ID, req.Password); err != nil {
		WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// List возвращает страницу пользователей (только администратор).
//
// @Summary      Список пользователей
// @Tags         Admin
// @Produce      json
// @Security     CookieAuth
// @Param        search  query     string  false  "Поиск по username/email"
// @Param        page    query     int     false  "Номер страницы"
// @Param        limit   query     int     false  "Размер страницы (1-100)"
// @Success      200     {object}  UserListResponse
// @Failure      401     {object}  ErrorResponse
// @Failure      403     {object}  ErrorResponse
// @Router       /api/users [get]
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, total, err := h.users.List(r.Context(), r.URL.Query().Get("search"), page, limit)
	if err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, UserListResponse{
		Items: items, Total: total, Page: max(page, 1), Limit: limitOrDefault(limit),
	})
}

// AdminDelete удаляет пользователя по id (только администратор).
//
// @Summary      Удалить пользователя
// @Tags         Admin
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string  true  "CSRF-токен"
// @Param        id            path    string  true  "UUID пользователя"
// @Success      204
// @Failure      400  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/users/{id} [delete]
func (h *UserHandler) AdminDelete(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteErr(w, apperr.Validation("Некорректный id", nil))
		return
	}
	if err := h.users.AdminDelete(r.Context(), u.ID, id); err != nil {
		WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
