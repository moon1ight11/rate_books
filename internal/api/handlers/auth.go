package handlers

import (
	"net/http"
	"rate_books/internal/api/middlewares"
	authservice "rate_books/internal/services/auth-service"
)

type AuthHandler struct{ auth *authservice.AuthService }

// RegisterRequest — данные регистрации.
type RegisterRequest struct {
	Username        string `json:"username" example:"reader"`
	Email           string `json:"email" example:"reader@example.com"`
	Password        string `json:"password" example:"secret123"`
	ConfirmPassword string `json:"confirm_password" example:"secret123"`
}

// LoginRequest — данные входа.
type LoginRequest struct {
	Email    string `json:"email" example:"reader@example.com"`
	Password string `json:"password" example:"secret123"`
}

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
	if err := DecodeJSON(r, &req); err != nil {
		WriteErr(w, err)
		return
	}
	res, err := h.auth.Register(r.Context(), authservice.RegisterInput{
		Username:        req.Username,
		Email:           req.Email,
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
	})
	if err != nil {
		WriteErr(w, err)
		return
	}
	setAuthCookies(w, res.AccessJWT, res.CSRFToken)
	WriteJSON(w, http.StatusCreated, AuthResponse{User: authUserInfo(res)})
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
	if err := DecodeJSON(r, &req); err != nil {
		WriteErr(w, err)
		return
	}
	res, err := h.auth.Login(r.Context(), authservice.LoginInput{Email: req.Email, Password: req.Password})
	if err != nil {
		WriteErr(w, err)
		return
	}
	setAuthCookies(w, res.AccessJWT, res.CSRFToken)
	WriteJSON(w, http.StatusOK, AuthResponse{User: authUserInfo(res)})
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

// ChangePasswordRequest — данные смены пароля.
type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password" example:"old-secret-1"`
	NewPassword     string `json:"new_password" example:"new-secret-2"`
	ConfirmPassword string `json:"confirm_password" example:"new-secret-2"`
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
	if err := DecodeJSON(r, &req); err != nil {
		WriteErr(w, err)
		return
	}
	if err := h.auth.ChangePassword(r.Context(), u.ID, authservice.ChangePasswordInput{
		OldPassword: req.OldPassword, NewPassword: req.NewPassword, ConfirmPassword: req.ConfirmPassword,
	}); err != nil {
		WriteErr(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, MessageResponse{Message: "Пароль успешно изменён"})
}

func authUserInfo(res *authservice.AuthResult) AuthUserInfo {
	return AuthUserInfo{
		ID:       res.User.ID,
		Username: res.User.Username,
		Email:    res.User.Email,
		IsAdmin:  res.User.IsAdmin,
	}
}

func setAuthCookies(w http.ResponseWriter, jwtStr, csrf string) {
	http.SetCookie(w, &http.Cookie{
		Name: "access_token", Value: jwtStr, Path: "/", MaxAge: 86400,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name: "csrf_token", Value: csrf, Path: "/", MaxAge: 86400,
		HttpOnly: false, SameSite: http.SameSiteLaxMode,
	})
}

func clearAuthCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "access_token", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	http.SetCookie(w, &http.Cookie{Name: "csrf_token", Value: "", Path: "/", MaxAge: -1})
}
