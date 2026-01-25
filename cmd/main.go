package main

import (
	"log"
	"rate_books/internal/api"
	"rate_books/internal/api/handlers"
	"rate_books/internal/api/jwt"
	"rate_books/internal/config"
	"rate_books/internal/services/authorsService"
	"rate_books/internal/services/booksService"
	"rate_books/internal/services/usersService"
	"rate_books/internal/storage"
	"rate_books/internal/storage/repos/authors"
	"rate_books/internal/storage/repos/books"
	"rate_books/internal/storage/repos/users"
)

func main() {
	// инициализация конфигурации
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config", err)
	}

	// соединение с БД
	db, err := storage.NewStorage(cfg)
	if err != nil {
		log.Fatal("Failed to connect DB")
	}

	// применение миграций
	err = db.UpMigrations()
	if err != nil {
		log.Fatal("Failed to upping migrations", err)
	}

	// инициализация зависимостей
	jwtService := jwt.NewJWTService(cfg.JWT.Secret, cfg.JWT.Expiration)

	usersRepo := users.NewUserRepo(db)
	authorsRepo := authors.NewAuthorsRepo(db)
	booksRepo := books.NewBooksRepo(db)

	usersService := usersService.NewUsersService(usersRepo)
	authorsService := authorsService.NewAuthorsService(authorsRepo)
	booksService := booksService.NewBooksService(booksRepo, authorsService)

	authHandler := handlers.NewAuthHandler(usersService, jwtService)
	usersHandler := handlers.NewUsersHandler(usersService, jwtService)
	authorsHandler := handlers.NewAuthorsHandler(authorsService, jwtService)
	booksHandler := handlers.NewBooksHandler(booksService, jwtService)

	// инициализация роутера
	router := api.NewRouter(
		authHandler,
		usersHandler,
		booksHandler,
		authorsHandler,
	)

	// инициализация роутов
	router.Init(jwtService)

	// запуск роутера
	err = router.Run()
	if err != nil {
		log.Fatal("Failed to run Gin router", err)
	}
}
