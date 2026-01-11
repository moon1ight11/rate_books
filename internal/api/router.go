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
	publicGroup.GET("")
	//// АВТОРЫ ////
	// авторы с наивысшим средним рейтингом
	publicGroup.GET("")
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

	// обновление пользователя

	// удаление пользователя

	//// КНИГИ ////
	// создание книги

	// получение всех книг пользователя

	// получение одной книги пользователя

	// обновление книги

	// удаление книги

	//// АВТОРЫ ////
	// получение всех авторов в системе

	// получение всех авторов пользователя

	// получение одного автора

	// обновление автора

	// удаление автора (и всех его книг)

	// АДМИН // --- доступно только админам
	//// ЮЗЕРЫ ////
	// создание админа

	// получение всех пользователей

	// получение одного пользователя

	// изменение роли пользователя

	// удаление одного пользователя

	//// КНИГИ ////
	// получение всех книг на сайте

	// получение всех книг одного пользователя

	// получение одной книги одного пользователя

	// обновление книги одного пользователя

	// удаление книги пользователя

	//// АВТОРЫ ////
	// получение всех авторов одного пользователя

	// получение одного автора одного пользователя

	// обновление автора одного пользователя

}
