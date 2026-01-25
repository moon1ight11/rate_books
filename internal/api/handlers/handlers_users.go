package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"log"
	"net/http"
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/usersService"
	"regexp"
	"strings"
)

type UsersHandler struct {
	usersService *usersService.UsersService
	jwtService   jwt.TokenService
}

func NewUsersHandler(usersService *usersService.UsersService, jwtService jwt.TokenService) *UsersHandler {
	return &UsersHandler{
		usersService: usersService,
		jwtService:   jwtService}
}

// создание админа (для админа)
func (u *UsersHandler) CreateAdmin(c *gin.Context) {
	// получаем пользователя с фронта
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

	userId, err := u.usersService.CreateAdmin(user)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user_id": userId})
}

// получение данных пользователя
func (u *UsersHandler) GetUser(c *gin.Context) {
	// получаем id из контекста
	userIDValue, exist := c.Get("UserId")
	if !exist {
		c.JSON(http.StatusForbidden, gin.H{"error": "User ID not found"})
		return
	}

	// приводим значение к uuid
	UserId, ok := userIDValue.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID type"})
		return
	}

	user, err := u.usersService.UserGet(UserId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"user": user})
}

// получение одного пользователя (для админа)
func (u *UsersHandler) GetOneUser(c *gin.Context) {
	// получаем id пользователя из параметров
	idStr := c.Param("user_id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": "Error in parse uuid"})
		return
	}

	user, err := u.usersService.UserGet(userID)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// получение списка юзеров с фильтром на роль (для админа)
func (u *UsersHandler) GetAllUsers(c *gin.Context) {
	// получаем роль из параметров
	param := c.Query("role")
	role := models.Role(param)

	users, err := u.usersService.UsersByRoleGet(role)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"users": users})
}

// обновление пользователя
func (u *UsersHandler) UpdateUser(c *gin.Context) {
	// получаем id из контекста
	userIDValue, exist := c.Get("UserId")
	if !exist {
		c.JSON(http.StatusForbidden, gin.H{"error": "User ID not found"})
		return
	}

	// приводим значение к uuid
	UserId, ok := userIDValue.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID type"})
		return
	}

	var UpdatedUser models.UserUpdate

	// устанавливаем user_id
	UpdatedUser.ID = UserId

	// получаем обновленного пользователя с фронта
	if err := c.ShouldBindJSON(&UpdatedUser); err != nil {
		log.Println("Error in ShouldBindJSON", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// если обновляется имя - чтобы было не пустое
	if UpdatedUser.Name != nil {
		if strings.TrimSpace(*UpdatedUser.Name) == "" {
			log.Println("New name is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New name is empty"})
			return
		}
	}

	// если обновляется пароль - чтобы не был пустым
	if UpdatedUser.Password != nil {
		if strings.TrimSpace(*UpdatedUser.Password) == "" {
			log.Println("New pass is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New pass is empty"})
			return
		}
	}

	// если обновляется почта
	if UpdatedUser.Email != nil {
		// проверяем, похожа ли новая почта на почту
		pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
		matched, err := regexp.MatchString(pattern, *UpdatedUser.Email)
		if err != nil {
			log.Println("Error in MatchString", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// если нет - отклоняем
		if !matched {
			log.Println("New email not looks like email")
			c.JSON(http.StatusBadRequest, gin.H{"error": "New email not looks like email"})
			return
		}
	}

	// проверка уникальности новых почты и имени
	if UpdatedUser.Email != nil || UpdatedUser.Name != nil {
		var userNumber, userEmail string

		if UpdatedUser.Name != nil {
			userNumber = *UpdatedUser.Name
		}

		if UpdatedUser.Email != nil {
			userEmail = *UpdatedUser.Email
		}

		userCheck, err := u.usersService.UserCheck(userNumber, userEmail)
		if err != nil {
			log.Println(err)
			c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
			return
		}

		if userCheck {
			log.Println("Name or email already exist")
			c.JSON((http.StatusUnauthorized), gin.H{"error": "Name or email already exist"})
			return
		}
	}

	// обновляем нужные поля
	err := u.usersService.UserUpdate(
		UpdatedUser.Name,
		UpdatedUser.Password,
		UpdatedUser.Email,
		UpdatedUser.ID,
	)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	// получение структуры обновленного пользователя
	foundUser, err := u.usersService.UserGet(UpdatedUser.ID)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"UpdatedUser": foundUser})
}

// обновление роли (для админа)
func (u *UsersHandler) UpdateRole(c *gin.Context) {
	// получаем id пользователя из параметров
	idStr := c.Param("user_id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": "Error in parse uuid"})
		return
	}

	// получаем роль с фронта
	var role models.RoleUpdate
	if err := c.ShouldBindJSON(&role); err != nil {
		log.Println("Error in ShouldBindJSON", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	roleApi := models.Role(role.Role)

	err = u.usersService.UpdateRole(roleApi, userID)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	user, err := u.usersService.UserGet(userID)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// удаление пользователя
func (u *UsersHandler) DeleteUser(c *gin.Context) {
	// получаем id из контекста
	userIDValue, exist := c.Get("UserId")
	if !exist {
		c.JSON(http.StatusForbidden, gin.H{"error": "User ID not found"})
		return
	}

	// приводим значение к uuid
	UserId, ok := userIDValue.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID type"})
		return
	}

	// находим пользователя по id
	_, err := u.usersService.UserGet(UserId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	// удаляем пользователя
	err = u.usersService.UserDelete(UserId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.SetCookie("cookie", "1", -1, "/", "", false, false)

	c.JSON(http.StatusOK, gin.H{"message": "delete is complete"})
}

// удаление пользователя (для админа)
func (u *UsersHandler) DeleteOneUser(c *gin.Context) {
	// получаем id пользователя из параметров
	idStr := c.Param("user_id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": "Error in parse uuid"})
		return
	}

	// находим пользователя в БД
	_, err = u.usersService.UserGet(userID)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	// удаляем пользователя
	err = u.usersService.UserDelete(userID)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "delete is complete"})
}
