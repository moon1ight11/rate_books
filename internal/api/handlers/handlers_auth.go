package handlers

import (
	"rate_books/internal/jwt"
	"rate_books/internal/services"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	usersService *services.UsersService
	jwtService jwt.TokenService
}

func NewAuthHandler(userService *services.UsersService, jwtService jwt.TokenService) *AuthHandler {
	return &AuthHandler{
		usersService: userService,
		jwtService:  jwtService,
	}
}

// регистрация
func (u *AuthHandler) SignUp (c *gin.Context) {

}

// аутентификация
func (u *AuthHandler) SignIn (c *gin.Context) {

}

// деаутентификация
func (u *AuthHandler) SignOut (c *gin.Context) {

}