package handlers

import (
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/users"
	"strings"
)

type AuthHandler struct {
	usersService *users.UsersService
	jwtService   jwt.TokenService
}

func NewAuthHandler(userService *users.UsersService, jwtService jwt.TokenService) *AuthHandler {
	return &AuthHandler{
		usersService: userService,
		jwtService:   jwtService,
	}
}

// регистрация
func (u *AuthHandler) SignUp(c *gin.Context) {
	// получаем данные пользователя с фронта
	var user models.UserRegister
	if err := c.ShouldBindJSON(&user); err != nil {
		log.Println("Error in ShouldBindJSON", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	// проверка заполненности имени пользователя
	if strings.TrimSpace(user.Name) == "" {
		log.Println("Name is empty")
		c.JSON((http.StatusBadRequest), gin.H{"error": "Name is empty"})
		return
	}

	// проверка заполненности почты
	if strings.TrimSpace(user.Email) == "" {
		log.Println("Email is empty")
		c.JSON((http.StatusBadRequest), gin.H{"error": "Email is empty"})
		return
	}

	// проверка заполненности пароля
	if strings.TrimSpace(user.Password) == "" {
		log.Println("Pass is empty")
		c.JSON((http.StatusBadRequest), gin.H{"error": "Pass is empty"})
		return
	}

	// проверяем, есть ли пользователь с указанной почтой или именем

	// добавляем пользователя в БД

	// генерируем токен

	// устанавливаем куки

}

// авторизация
func (u *AuthHandler) SignIn(c *gin.Context) {
	// получаем данные пользователя с фронта
	var user models.UserAutorization
	if err := c.ShouldBindJSON(&user); err != nil {
		log.Println("Error in ShouldBindJSON", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	// проверка заполненности пароля
	if strings.TrimSpace(user.Password) == "" {
		log.Println("Pass is empty")
		c.JSON((http.StatusBadRequest), gin.H{"error": "Pass is empty"})
		return
	}

	// проверка заполненности почты
	if strings.TrimSpace(user.Email) == "" {
		log.Println("Email is empty")
		c.JSON((http.StatusBadRequest), gin.H{"error": "Email is empty"})
		return
	}

	// проверка пользователя

	// генерируем токен

	// устанавливаем куки

}

// выход из профиля
func (u *AuthHandler) SignOut(c *gin.Context) {
	c.SetCookie("cookie", "1", -1, "/", "", false, false)

	c.JSON(http.StatusOK, gin.H{"message": "success"})
}
