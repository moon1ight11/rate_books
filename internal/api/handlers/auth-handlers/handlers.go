package authhandlers

import (
	"net/http"
	"rate_books/internal/api/handlers/helpers"
	"rate_books/internal/api/handlers/models"
	"rate_books/internal/api/middlewares"
	authservice "rate_books/internal/services/auth-service"
)

// Register создаёт нового пользователя и устанавливает auth/csrf cookie.
//
// @Summary      Регистрация пользователя
// @Description  Создаёт пользователя и выставляет cookie access_token и csrf_token.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      RegisterRequest  true  "Данные регистрации"
// @Success      201      {object}  AuthResponse
// @Failure      400      {object}  ErrorResponse
// @Failure      409      {object}  ErrorResponse
// @Router       /api/auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.WriteErr(w, err)
		return
	}
	res, err := h.Auth.Register(r.Context(), authservice.RegisterInput{
		Username:        req.Username,
		Email:           req.Email,
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
	})
	if err != nil {
		helpers.WriteErr(w, err)
		return
	}
	setAuthCookies(w, res.AccessJWT, res.CSRFToken)
	helpers.WriteJSON(w, http.StatusCreated, models.AuthResponse{User: authUserInfo(res)})
}

// Login проверяет учётные данные и устанавливает auth/csrf cookie.
//
// @Summary      Вход
// @Description  Проверяет email и пароль, выставляет cookie access_token и csrf_token.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      LoginRequest  true  "Учётные данные"
// @Success      200      {object}  AuthResponse
// @Failure      400      {object}  ErrorResponse
// @Failure      401      {object}  ErrorResponse
// @Router       /api/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.WriteErr(w, err)
		return
	}
	res, err := h.Auth.Login(r.Context(), authservice.LoginInput{Email: req.Email, Password: req.Password})
	if err != nil {
		helpers.WriteErr(w, err)
		return
	}
	setAuthCookies(w, res.AccessJWT, res.CSRFToken)
	helpers.WriteJSON(w, http.StatusOK, models.AuthResponse{User: authUserInfo(res)})
}

// Logout очищает auth/csrf cookie.
//
// @Summary      Выход
// @Tags         Auth
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string  true  "CSRF-токен"
// @Success      204
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Router       /api/auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	clearAuthCookies(w)
	w.WriteHeader(http.StatusNoContent)
}

// ChangePassword меняет пароль текущего пользователя.
//
// @Summary      Смена пароля
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Security     CookieAuth
// @Param        X-CSRF-Token  header  string                 true  "CSRF-токен"
// @Param        request       body    ChangePasswordRequest  true  "Пароли"
// @Success      200  {object}  MessageResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Router       /api/auth/password [put]
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	u, _ := middlewares.UserFromCtx(r.Context())
	var req ChangePasswordRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.WriteErr(w, err)
		return
	}
	if err := h.Auth.ChangePassword(r.Context(), u.ID, authservice.ChangePasswordInput{
		OldPassword: req.OldPassword, NewPassword: req.NewPassword, ConfirmPassword: req.ConfirmPassword,
	}); err != nil {
		helpers.WriteErr(w, err)
		return
	}
	helpers.WriteJSON(w, http.StatusOK, models.MessageResponse{Message: "Пароль успешно изменён"})
}
