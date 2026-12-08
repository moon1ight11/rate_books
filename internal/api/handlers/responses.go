package handlers

import (
	"rate_books/internal/models"
	"rate_books/internal/repos/stats"
	"rate_books/internal/services/shared"

	"github.com/google/uuid"
)

// Псевдонимы доменных моделей для аннотаций swag.
type (
	User     = models.User
	Book     = models.Book
	Genre    = models.Genre
	Cover    = models.Cover
	UserBook = models.UserBook
	MyStats  = stats.MyStats
)

// ErrorResponse — стандартный формат ошибки API.
type ErrorResponse struct {
	Error AppErrorBody `json:"error"`
}

// AppErrorBody — тело ошибки.
type AppErrorBody struct {
	Code    string         `json:"code" example:"VALIDATION_ERROR"`
	Message string         `json:"message" example:"Некорректный JSON"`
	Details map[string]any `json:"details,omitempty"`
}

// MessageResponse — простое текстовое сообщение.
type MessageResponse struct {
	Message string `json:"message" example:"Операция выполнена"`
}

// limitOrDefault возвращает лимит страницы с учётом допустимого диапазона.
func limitOrDefault(limit int) int {
	_, l := shared.NormalizePage(1, limit)
	return l
}

// ---- Auth ----

// AuthUserInfo — краткая информация о пользователе для ответа аутентификации.
type AuthUserInfo struct {
	ID       uuid.UUID `json:"id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	Username string    `json:"username" example:"reader"`
	Email    string    `json:"email" example:"reader@example.com"`
	IsAdmin  bool      `json:"is_admin" example:"false"`
}

// AuthResponse — ответ register/login.
type AuthResponse struct {
	User AuthUserInfo `json:"user"`
}

// ---- Users ----

// UserListResponse — страница пользователей.
type UserListResponse struct {
	Items []*models.User `json:"items"`
	Total int            `json:"total" example:"42"`
	Page  int            `json:"page" example:"1"`
	Limit int            `json:"limit" example:"10"`
}

// ---- Authors ----

// AuthorResponse — ответ с одним автором.
type AuthorResponse struct {
	Author models.Author `json:"author"`
}

// AuthorListResponse — страница авторов.
type AuthorListResponse struct {
	Items []*models.Author `json:"items"`
	Total int              `json:"total" example:"42"`
	Page  int              `json:"page" example:"1"`
	Limit int              `json:"limit" example:"10"`
}

// MergeResponse — результат слияния авторов.
type MergeResponse struct {
	Message         string    `json:"message" example:"Авторы объединены"`
	PrimaryAuthorID uuid.UUID `json:"primary_author_id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	BooksMoved      int       `json:"books_moved" example:"3"`
	BooksMerged     int       `json:"books_merged" example:"1"`
}

// ---- Books ----

// BookListResponse — страница книг.
type BookListResponse struct {
	Items []*models.Book `json:"items"`
	Total int            `json:"total" example:"42"`
	Page  int            `json:"page" example:"1"`
	Limit int            `json:"limit" example:"10"`
}

// ---- Genres ----

// GenreListResponse — список жанров.
type GenreListResponse struct {
	Items []*models.Genre `json:"items"`
}

// ---- My books ----

// MyBooksListResponse — страница книг пользователя.
type MyBooksListResponse struct {
	Items []*models.UserBook `json:"items"`
	Total int                `json:"total" example:"42"`
	Page  int                `json:"page" example:"1"`
	Limit int                `json:"limit" example:"10"`
}

// ---- Admin ----

// AdminStatsResponse — агрегированная статистика для администратора.
type AdminStatsResponse struct {
	TotalUsers     int `json:"total_users" example:"100"`
	TotalBooks     int `json:"total_books" example:"500"`
	TotalAuthors   int `json:"total_authors" example:"120"`
	TotalGenres    int `json:"total_genres" example:"20"`
	TotalUserBooks int `json:"total_user_books" example:"300"`
}

// ---- Health ----

// HealthResponse — состояние сервиса.
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
	DB     string `json:"db" example:"ok"`
}
