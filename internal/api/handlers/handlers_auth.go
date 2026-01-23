package handlers

import (
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/usersService"
	"strings"
)
 
type AuthHandler struct {
	usersService *usersService.UsersService
	jwtService   jwt.TokenService
}

func NewAuthHandler(userService *usersService.UsersService, jwtService jwt.TokenService) *AuthHandler {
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
		log.Println("Password is empty")
		c.JSON((http.StatusBadRequest), gin.H{"error": "Password is empty"})
		return
	}

	// проверяем, есть ли пользователь с указанной почтой или именем
	exist, err := u.usersService.UserCheck(user.Email, user.Name)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err})
		return
	}
	if exist {
		log.Println("Name or email already exist")
		c.JSON((http.StatusBadRequest), gin.H{"error": "Name or email already exist"})
		return
	}

	// добавляем пользователя в БД
	userId, err := u.usersService.UserAdd(user)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err})
		return
	}

	// генерируем токен
	token, err := u.jwtService.GenerateToken(userId, user.Name, user.Email, user.Role)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	// устанавливаем куки
	c.SetCookie("cookie", token, 3600, "/", "", false, true)

	c.JSON(http.StatusCreated, gin.H{"user_id": userId})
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
		log.Println("Password is empty")
		c.JSON((http.StatusBadRequest), gin.H{"error": "Password is empty"})
		return
	}

	// проверка заполненности почты
	if strings.TrimSpace(user.Email) == "" {
		log.Println("Email is empty")
		c.JSON((http.StatusBadRequest), gin.H{"error": "Email is empty"})
		return
	}

	// верификация пользователя
	foundUser, err := u.usersService.UserVerification(user)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusUnauthorized), gin.H{"error": err.Error()})
		return
	}

	// генерируем токен
	token, err := u.jwtService.GenerateToken(foundUser.Id, foundUser.Name, foundUser.Email, foundUser.Role)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	// устанавливаем куки
	c.SetCookie("cookie", token, 3600, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"user_id": foundUser.Id})
}

// выход из профиля
func (u *AuthHandler) SignOut(c *gin.Context) {
	c.SetCookie("cookie", "1", -1, "/", "", false, false)

	c.JSON(http.StatusOK, gin.H{"message": "success"})
}
