package api

import (
	"rate_books/internal/api/handlers"
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/middlewares"

	"github.com/gin-gonic/gin"
)

type Router struct {
	authHandler    *handlers.AuthHandler
	usersHandler   *handlers.UsersHandler
	booksHandler   *handlers.BooksHandler
	authorsHandler *handlers.AuthorsHandler
	ginEngine      *gin.Engine
}

func NewRouter(
	authHandler *handlers.AuthHandler,
	usersHandler *handlers.UsersHandler,
	booksHandler *handlers.BooksHandler,
	authorsHandler *handlers.AuthorsHandler,
) *Router {
	return &Router{
		authHandler:    authHandler,
		usersHandler:   usersHandler,
		booksHandler:   booksHandler,
		authorsHandler: authorsHandler,
		ginEngine:      gin.Default(),
	}
}

func (r *Router) Run() error {
	err := r.ginEngine.Run(":8080")
	if err != nil {
		return err
	}

	return nil
}

func (r *Router) Init(jwtService jwt.TokenService) {
	// MIDDLEWARE с корсами
	r.ginEngine.Use(middlewares.CORS())

	// группировка роутов
	authGroup := r.ginEngine.Group("/api/v1/auth")
	publicGroup := r.ginEngine.Group("/api/v1/public")
	basicGroup := r.ginEngine.Group("/api/v1/private/basic")
	adminGroup := r.ginEngine.Group("/api/v1/private/admin")

	// MIDDLEWARE для общей аутентификации
	basicGroup.Use(middlewares.Auth(jwtService))
	adminGroup.Use(middlewares.Auth(jwtService))

	// MIDDLEWARE для проверки ролей
	basicGroup.Use(middlewares.AuthUser())
	adminGroup.Use(middlewares.AuthAdmin())

	// ПУБЛИЧНЫЕ // --- доступно любым пользователям
	//// КНИГИ ////
	// книги с наивысшим средним рейтингом
	publicGroup.GET("/books/top", r.booksHandler.TopTenBooks)
	//// АВТОРЫ ////
	// авторы с наивысшим средним рейтингом
	publicGroup.GET("/authors/top", r.authorsHandler.TopTenAuthors)

	// АУТЕНТИФИКАЦИЯ //
	// регистрация
	authGroup.POST("/sign-up", r.authHandler.SignUp)
	// авторизация
	authGroup.POST("/sign-in", r.authHandler.SignIn)
	// разлогин
	authGroup.GET("/sign-out", r.authHandler.SignOut)

	// БАЗОВЫЙ // --- доступно любым авторизированным пользователям
	//// ЮЗЕРЫ ////
	// получение данных пользователя
	basicGroup.GET("/users", r.usersHandler.GetUser)
	// обновление пользователя
	basicGroup.PATCH("/users", r.usersHandler.UpdateUser)
	// удаление пользователя
	basicGroup.DELETE("/users", r.usersHandler.DeleteUser)
	//// КНИГИ ////
	// создание книги
	basicGroup.POST("/users/books", r.booksHandler.CreateBook)
	// получение всех книг пользователя
	basicGroup.GET("/users/books", r.booksHandler.GetAllUserBooks)
	// получение одной книги пользователя
	basicGroup.GET("/users/books/:book_id", r.booksHandler.GetOneBook)
	// обновление книги
	basicGroup.PATCH("/users/books", r.booksHandler.UpdateBook)
	// удаление книги
	basicGroup.DELETE("/users/books/:book_id", r.booksHandler.DeleteBook)
	//// АВТОРЫ ////
	// создание автора
	basicGroup.POST("/users/authors", r.authorsHandler.CreateAuthor)
	// получение всех авторов в системе
	basicGroup.GET("/authors", r.authorsHandler.GetAllAuthors)
	// получение всех авторов пользователя
	basicGroup.GET("/users/authors", r.authorsHandler.GetAllUserAuthors)
	// получение одного автора
	basicGroup.GET("/users/authors/:author_id", r.authorsHandler.GetAuthorById)
	// обновление автора
	basicGroup.PATCH("/users/authors/:author_id", r.authorsHandler.UpdateAuthor)

	// АДМИН // --- доступно только админам
	//// ЮЗЕРЫ ////
	// создание админа
	adminGroup.POST("/users", r.usersHandler.CreateAdmin)
	// получение всех пользователей с фильтром по роли
	adminGroup.GET("/users", r.usersHandler.GetAllUsers)
	// получение одного пользователя
	adminGroup.GET("/users/:user_id", r.usersHandler.GetOneUser)
	// изменение роли пользователя
	adminGroup.PATCH("/users/:user_id", r.usersHandler.UpdateRole)
	// удаление одного пользователя
	adminGroup.DELETE("/users/:user_id", r.usersHandler.DeleteOneUser)
	//// КНИГИ ////
	// получение всех книг на сайте
	adminGroup.GET("/books")
	// получение всех книг одного пользователя
	adminGroup.GET("/users/books/:user_id")
	// получение одной книги
	adminGroup.GET("/books/:book_id")
	// обновление книги одного пользователя
	adminGroup.PATCH("/books/:book_id")
	// удаление книги пользователя
	adminGroup.DELETE("/books/:book_id")
	//// АВТОРЫ ////
	// получение всех авторов одного пользователя
	adminGroup.GET("/users/authors/:user_id")
	// получение одного автора
	adminGroup.GET("/authors/:author_id")
	// обновление автора одного пользователя
	adminGroup.PATCH("/authors/:author_id")
}
