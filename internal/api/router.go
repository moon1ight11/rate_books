package api

import (
	"rate_books/internal/api/handlers"
	"rate_books/internal/api/jwt"
	"rate_books/internal/api/middlewares"
	"rate_books/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

type Router struct {
	logger         logger.Logger
	authHandler    *handlers.AuthHandler
	usersHandler   *handlers.UsersHandler
	booksHandler   *handlers.BooksHandler
	authorsHandler *handlers.AuthorsHandler
	jwtService     jwt.TokenService
	engine         *fiber.App
}

func NewRouter(
	authHandler *handlers.AuthHandler,
	usersHandler *handlers.UsersHandler,
	booksHandler *handlers.BooksHandler,
	authorsHandler *handlers.AuthorsHandler,
	jwtService jwt.TokenService,
	logger logger.Logger,
) *Router {
	return &Router{
		authHandler:    authHandler,
		usersHandler:   usersHandler,
		booksHandler:   booksHandler,
		authorsHandler: authorsHandler,
		jwtService:     jwtService,
		logger:         logger,
		engine: fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				code := fiber.StatusInternalServerError
				if e, ok := err.(*fiber.Error); ok {
					code = e.Code
				}
				return c.Status(code).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		}),
	}
}

func (r *Router) Run() error {
	r.Init()
	return r.engine.Listen(":8080")
}

func (r *Router) Shutdown() error {
	return r.engine.Shutdown()
}

func (r *Router) Init() {
	// CORS middleware
	r.engine.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000",
		AllowCredentials: true,
		AllowHeaders:     "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Accept, Origin, Cache-Control, X-Requested-With",
		AllowMethods:     "POST, OPTIONS, GET, PUT, PATCH, DELETE",
	}))

	// Группировка роутов
	api := r.engine.Group("/api/v1")

	authGroup := api.Group("/auth")
	publicGroup := api.Group("/public")
	basicGroup := api.Group("/private/basic")
	adminGroup := api.Group("/private/admin")

	// Middleware для аутентификации
	basicGroup.Use(middlewares.Auth(r.jwtService, r.logger))
	adminGroup.Use(middlewares.Auth(r.jwtService, r.logger))

	// Middleware для проверки ролей
	basicGroup.Use(middlewares.AuthUser(r.logger))
	adminGroup.Use(middlewares.AuthAdmin(r.logger))

	// === ПУБЛИЧНЫЕ РОУТЫ ===
	// Книги с наивысшим средним рейтингом
	publicGroup.Get("/books/top", r.booksHandler.TopTenBooks)
	// Авторы с наивысшим средним рейтингом
	publicGroup.Get("/authors/top", r.authorsHandler.TopTenAuthors)

	// === АУТЕНТИФИКАЦИЯ ===
	// Регистрация
	authGroup.Post("/sign-up", r.authHandler.SignUp)
	// Авторизация
	authGroup.Post("/sign-in", r.authHandler.SignIn)
	// Разлогин
	authGroup.Get("/sign-out", r.authHandler.SignOut)

	// === БАЗОВЫЙ ДОСТУП ===
	// Юзеры
	basicGroup.Get("/users", r.usersHandler.GetUser)
	basicGroup.Patch("/users", r.usersHandler.UpdateUser)
	basicGroup.Delete("/users", r.usersHandler.DeleteUser)

	// Книги
	basicGroup.Post("/users/books", r.booksHandler.CreateBook)
	basicGroup.Get("/users/books", r.booksHandler.GetAllUserBooks)
	basicGroup.Get("/users/books/:book_id", r.booksHandler.GetOneBook)
	basicGroup.Patch("/users/books/:book_id", r.booksHandler.UpdateBook)
	basicGroup.Delete("/users/books/:book_id", r.booksHandler.DeleteBook)

	// Авторы
	basicGroup.Post("/users/authors", r.authorsHandler.CreateAuthor)
	basicGroup.Get("/authors", r.authorsHandler.GetAllAuthors)
	basicGroup.Get("/users/authors", r.authorsHandler.GetAllUserAuthors)
	basicGroup.Get("/users/authors/:author_id", r.authorsHandler.GetAuthorById)
	basicGroup.Patch("/users/authors/:author_id", r.authorsHandler.UpdateAuthor)

	// === АДМИН ДОСТУП ===
	// Юзеры
	adminGroup.Post("/users", r.usersHandler.CreateAdmin)
	adminGroup.Get("/users", r.usersHandler.GetAllUsers)
	adminGroup.Get("/users/:user_id", r.usersHandler.GetOneUser)
	adminGroup.Patch("/users/:user_id", r.usersHandler.UpdateRole)
	adminGroup.Delete("/users/:user_id", r.usersHandler.DeleteOneUser)

	// Книги
	adminGroup.Get("/books", r.booksHandler.GetAllBooks)
	adminGroup.Patch("/books", r.booksHandler.UpdateAnyBook)
	adminGroup.Delete("/books/:book_id", r.booksHandler.DeleteAnyBook)

	// Авторы
	adminGroup.Patch("/authors/:author_id", r.authorsHandler.UpdateAuthor)
}
