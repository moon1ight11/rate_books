package userhandlers

import (
	usersservice "rate_books/internal/services/users-service"
)

type UserHandler struct {
	Users *usersservice.UserService
}
