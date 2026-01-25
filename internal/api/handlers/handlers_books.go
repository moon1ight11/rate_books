package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"log"
	"net/http"
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/models"
	"rate_books/internal/services/booksService"
	"strings"
)

type BooksHandler struct {
	booksService *booksService.BooksService
	jwtService   jwt.TokenService
}

func NewBooksHandler(booksService *booksService.BooksService, jwtService jwt.TokenService) *BooksHandler {
	return &BooksHandler{
		booksService: booksService,
		jwtService:   jwtService}
}

// создание книги
func (b *BooksHandler) CreateBook(c *gin.Context) {
	// получаем id из контекста
	userIDValue, exist := c.Get("UserId")
	if !exist {
		c.JSON(http.StatusForbidden, gin.H{"error": "User ID not found"})
		return
	}

	// приводим значение к uuid
	userId, ok := userIDValue.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID type"})
		return
	}

	// получаем книгу с фронта
	var book models.BookCreate
	if err := c.ShouldBindJSON(&book); err != nil {
		log.Println("Error in ShouldBindJSON", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	log.Println(book)

	// добавляем книгу в БД
	bookId, err := b.booksService.CreateBook(book, userId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"bookId": bookId})
}

// получение одной книги пользователя
func (b *BooksHandler) GetOneBook(c *gin.Context) {
	// получаем id юзер из контекста
	userIDValue, exist := c.Get("UserId")
	if !exist {
		c.JSON(http.StatusForbidden, gin.H{"error": "User ID not found"})
		return
	}

	// приводим значение к uuid
	userId, ok := userIDValue.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID type"})
		return
	}

	// получаем id книги из параметров
	idStr := c.Param("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": "Error in parse uuid"})
		return
	}

	book, err := b.booksService.GetOneBook(bookId, userId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"book": book})
}

// получение 10 книг с наивысшим средним рейтингом
func (b *BooksHandler) TopTenBooks(c *gin.Context) {
	books, err := b.booksService.TenBestBooks()
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err})
		return
	}

	c.JSON(http.StatusOK, gin.H{"books": books})
}

// получение всех книг пользователя
func (b *BooksHandler) GetAllUserBooks(c *gin.Context) {
	// получаем id из контекста
	userIDValue, exist := c.Get("UserId")
	if !exist {
		c.JSON(http.StatusForbidden, gin.H{"error": "User ID not found"})
		return
	}

	// приводим значение к uuid
	userId, ok := userIDValue.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID type"})
		return
	}

	// получаем список книг пользователя
	books, err := b.booksService.GetAllUserBooks(userId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"books": books})
}

// получение всех книг в системе (для админа)
func (b *BooksHandler) GetAllBooks(c *gin.Context) {
	books, err := b.booksService.GetAllBooks()
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"books": books})
}

// обновление книги
func (b *BooksHandler) UpdateBook(c *gin.Context) {
	// получаем id юзер из контекста
	userIDValue, exist := c.Get("UserId")
	if !exist {
		c.JSON(http.StatusForbidden, gin.H{"error": "User ID not found"})
		return
	}

	// приводим значение к uuid
	userId, ok := userIDValue.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID type"})
		return
	}

	// получаем id книги из параметров
	idStr := c.Param("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": "Error in parse uuid"})
		return
	}

	// получаем обновленную книгу с фронта
	var updatedBook models.UpdateBook
	if err := c.ShouldBindJSON(&updatedBook); err != nil {
		log.Println("Error in ShouldBindJSON", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	updatedBook.Id = bookId
	updatedBook.UserId = userId

	// проверяем поля
	if updatedBook.Title != nil {
		if strings.TrimSpace(*updatedBook.Title) == "" {
			log.Println("New title is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New title is empty"})
			return
		}
	}
	if updatedBook.AuthorId != nil {
		if updatedBook.AuthorId == &uuid.Nil {
			log.Println("New author Id is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New author Id is empty"})
			return
		}
	}
	if updatedBook.Genre != nil {
		if strings.TrimSpace(*updatedBook.Genre) == "" {
			log.Println("New genre is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New genre is empty"})
			return
		}
	}
	if updatedBook.Description != nil {
		if strings.TrimSpace(*updatedBook.Description) == "" {
			log.Println("New description is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New description is empty"})
			return
		}
	}
	if updatedBook.Grade != nil {
		if *updatedBook.Grade > 10 || *updatedBook.Grade < 0 {
			log.Println("Wrong grade")
			c.JSON((http.StatusBadRequest), gin.H{"error": "wrong grade"})
			return
		}
	}

	book, err := b.booksService.UpdateBook(updatedBook, userId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"book": book})
}

// обновление книги (для админа)
func (b *BooksHandler) UpdateAnyBook(c *gin.Context) {
	// получаем обновленную книгу с фронта
	var updatedBook models.UpdateBook
	if err := c.ShouldBindJSON(&updatedBook); err != nil {
		log.Println("Error in ShouldBindJSON", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	// проверяем поля
	if updatedBook.Title != nil {
		if strings.TrimSpace(*updatedBook.Title) == "" {
			log.Println("New title is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New title is empty"})
			return
		}
	}
	if updatedBook.AuthorId != nil {
		if updatedBook.AuthorId == &uuid.Nil {
			log.Println("New author Id is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New author Id is empty"})
			return
		}
	}
	if updatedBook.Genre != nil {
		if strings.TrimSpace(*updatedBook.Genre) == "" {
			log.Println("New genre is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New genre is empty"})
			return
		}
	}
	if updatedBook.Description != nil {
		if strings.TrimSpace(*updatedBook.Description) == "" {
			log.Println("New description is empty")
			c.JSON((http.StatusBadRequest), gin.H{"error": "New description is empty"})
			return
		}
	}
	if updatedBook.Grade != nil {
		if *updatedBook.Grade > 10 && *updatedBook.Grade < 0 {
			log.Println("Wrong grade")
			c.JSON((http.StatusBadRequest), gin.H{"error": "wrong grade"})
			return
		}
	}

	book, err := b.booksService.UpdateBook(updatedBook, updatedBook.UserId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"book": book})
}

// удаление книги
func (b *BooksHandler) DeleteBook(c *gin.Context) {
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

	// получаем id книги из параметров
	idStr := c.Param("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": "Error in parse uuid"})
		return
	}

	err = b.booksService.DeleteBook(bookId, userID)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"message": "successfull delete"})
}

// удаление книги (для админа)
func (b *BooksHandler) DeleteAnyBook(c *gin.Context) {
	// получаем id книги из параметров
	idStr := c.Param("book_id")
	bookId, err := uuid.Parse(idStr)
	if err != nil {
		log.Println("Error in parse uuid", err)
		c.JSON((http.StatusBadRequest), gin.H{"error": "Error in parse uuid"})
		return
	}

	err = b.booksService.DeleteAnyBook(bookId)
	if err != nil {
		log.Println(err)
		c.JSON((http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON((http.StatusOK), gin.H{"message": "successfull delete"})
}
