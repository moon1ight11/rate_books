package api

import (
	"rate_books/internal/api/handlers"
	"rate_books/internal/jwt"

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
	// мидлвар с корсами

	// группировка роутов
	publicGroup := r.ginEngine.Group("/v1/public")
	privateGroup := r.ginEngine.Group("/v1/private")
	authGroup := r.ginEngine.Group("/v1/auth")

	// мидлвар с аутентификацией

	// АУТЕНТИФИКАЦИЯ //
	// регистрация
	authGroup.POST("/sign-up", r.authHandler.SignUp)
	// авторизация
	authGroup.POST("/sign-in", r.authHandler.SignIn)
	// разлогин
	authGroup.GET("/sign-out", r.authHandler.SignOut)

	// ЮЗЕРЫ //

	// КНИГИ //

	// АВТОРЫ //
}
