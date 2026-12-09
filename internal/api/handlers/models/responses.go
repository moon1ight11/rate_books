package models

import (
	"rate_books/internal/models"
	"rate_books/internal/repos/stats"

	"github.com/google/uuid"
)

type (
	User     = models.User
	Book     = models.Book
	Genre    = models.Genre
	Cover    = models.Cover
	UserBook = models.UserBook
	MyStats  = stats.MyStats
)

type ErrorResponse struct {
	Error AppErrorBody `json:"error"`
}

type AppErrorBody struct {
	Code    string         `json:"code" example:"VALIDATION_ERROR"`
	Message string         `json:"message" example:"Некорректный JSON"`
	Details map[string]any `json:"details,omitempty"`
}

type MessageResponse struct {
	Message string `json:"message" example:"Операция выполнена"`
}

type AuthUserInfo struct {
	ID       uuid.UUID `json:"id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	Username string    `json:"username" example:"reader"`
	Email    string    `json:"email" example:"reader@example.com"`
	IsAdmin  bool      `json:"is_admin" example:"false"`
}

type AuthResponse struct {
	User AuthUserInfo `json:"user"`
}

type UserListResponse struct {
	Items []*models.User `json:"items"`
	Total int            `json:"total" example:"42"`
	Page  int            `json:"page" example:"1"`
	Limit int            `json:"limit" example:"10"`
}

type AuthorResponse struct {
	Author models.Author `json:"author"`
}

type AuthorListResponse struct {
	Items []*models.Author `json:"items"`
	Total int              `json:"total" example:"42"`
	Page  int              `json:"page" example:"1"`
	Limit int              `json:"limit" example:"10"`
}

type MergeResponse struct {
	Message         string    `json:"message" example:"Авторы объединены"`
	PrimaryAuthorID uuid.UUID `json:"primary_author_id" example:"6f1c2b9e-1a2b-4c3d-8e4f-0123456789ab"`
	BooksMoved      int       `json:"books_moved" example:"3"`
	BooksMerged     int       `json:"books_merged" example:"1"`
}

type BookListResponse struct {
	Items []*models.Book `json:"items"`
	Total int            `json:"total" example:"42"`
	Page  int            `json:"page" example:"1"`
	Limit int            `json:"limit" example:"10"`
}

type GenreListResponse struct {
	Items []*models.Genre `json:"items"`
}

type MyBooksListResponse struct {
	Items []*models.UserBook `json:"items"`
	Total int                `json:"total" example:"42"`
	Page  int                `json:"page" example:"1"`
	Limit int                `json:"limit" example:"10"`
}

type AdminStatsResponse struct {
	TotalUsers     int `json:"total_users" example:"100"`
	TotalBooks     int `json:"total_books" example:"500"`
	TotalAuthors   int `json:"total_authors" example:"120"`
	TotalGenres    int `json:"total_genres" example:"20"`
	TotalUserBooks int `json:"total_user_books" example:"300"`
}

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
	DB     string `json:"db" example:"ok"`
}
