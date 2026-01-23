package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"log"
	"net/http"
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/authorsService"
)

type AuthorsHandler struct {
	authorsService *authorsService.AuthorsService
	jwtService     jwt.TokenService
}

func NewAuthorsHandler(authorsService *authorsService.AuthorsService, jwtService jwt.TokenService) *AuthorsHandler {
	return &AuthorsHandler{
		authorsService: authorsService,
		jwtService:     jwtService}
}

// создание автора
func (a *AuthorsHandler) CreateAuthor(c *gin.Context) {
	// получаем автора с фронта
	var author models.AuthorCreate
	if err := c.ShouldBindJSON(&author); err != nil {
		log.Println("Error in ShouldBindJSON", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	// добавляем автора в БД
	authorId, err := a.authorsService.CreateAuthor(author)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"authorId": authorId})
}

// получение одного автора
func (a *AuthorsHandler) GetAuthorById(c *gin.Context) {
	// получаем id автора из параметров
	idStr := c.Param("author_id")
	authorId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": "Error in parse uuid"})
		return
	}

	author, err := a.authorsService.GetAuthorByID(authorId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"author": author})
}

// 10 авторов с наибольшим количеством прочитанных книг
func (a *AuthorsHandler) TopTenAuthors(c *gin.Context) {
	authors, err := a.authorsService.TenBestAuthors()
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"authors": authors})
}

// получение всех авторов одного пользователя
func (a *AuthorsHandler) GetAllUserAuthors(c *gin.Context) {
	// получаем id пользователя из контекста
	userIDValue, exist := c.Get("UserId")
	if !exist {
		c.JSON(http.StatusForbidden, gin.H{"error": "User ID not found"})
		return
	}

	// приводим значение к uuid
	userID, ok := userIDValue.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID type"})
		return
	}

	authors, err := a.authorsService.GetAllUserAuthors(userID)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"authors": authors})
}

// получение всех авторов в системе
func (a *AuthorsHandler) GetAllAuthors(c *gin.Context) {
	authors, err := a.authorsService.GetAllAuthors()
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"authors": authors})
}

// обновление автора
func (a *AuthorsHandler) UpdateAuthor(c *gin.Context) {
	// получаем id автора из параметров
	idStr := c.Param("author_id")
	authorId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": "Error in parse uuid"})
		return
	}

	// получаем автора с фронта
	var author models.AuthorUpdate
	if err := c.ShouldBindJSON(&author); err != nil {
		log.Println("Error in ShouldBindJSON", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	author.Id = authorId

	updatedAuthor, err := a.authorsService.UpdateAuthor(author)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"updatedAuthor": updatedAuthor})
}
