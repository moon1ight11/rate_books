package models

import "github.com/google/uuid"

// роли юзеров
type Role string

const (
	RoleBasic Role = "Basic"
	RoleAdmin Role = "Admin"
)

// авторизация юзера
type UserAutorization struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password"`
}

// регистрация юзера
type UserRegister struct {
	Name string `json:"name"`
	Role Role   `json:"role"`
	UserAutorization
}

// получение юзера
type UserGet struct {
	Id uuid.UUID `json:"user_id"`
	UserRegister
}

// обновление юзера
type UserUpdate struct {
	ID       uuid.UUID `json:"user_id"`
	Name     *string   `json:"name"`
	Password *string   `json:"password"`
	Email    *string   `json:"email" binding:"required,email"`
}

// обновление роли
type RoleUpdate struct {
	Role string `json:"role"`
}
