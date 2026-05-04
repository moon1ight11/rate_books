package app

import (
	"fmt"
	"log"
	"rate_books/internal/api"
	"rate_books/internal/api/handlers"
	"rate_books/internal/api/jwt"
	"rate_books/internal/config"
	"rate_books/internal/repos"
	"rate_books/internal/repos/authors"
	"rate_books/internal/repos/books"
	"rate_books/internal/repos/users"
	"rate_books/internal/services/authorsService"
	"rate_books/internal/services/booksService"
	"rate_books/internal/services/usersService"
	"rate_books/pkg/logger"
)

// Dependencies содержит все зависимости приложения
type Dependencies struct {
	Config         *config.Config
	Logger         logger.Logger
	DB             *repos.DataBase
	JWTService     jwt.TokenService
	UsersRepo      *users.Repo
	AuthorsRepo    *authors.Repo
	BooksRepo      *books.Repo
	UsersService   *usersService.UsersService
	AuthorsService *authorsService.AuthorsService
	BooksService   *booksService.BooksService
	AuthHandler    *handlers.AuthHandler
	UsersHandler   *handlers.UsersHandler
	AuthorsHandler *handlers.AuthorsHandler
	BooksHandler   *handlers.BooksHandler
	Router         *api.Router
}

func NewApp() (*Dependencies, error) {
	deps := &Dependencies{}

	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	deps.Config = cfg

	logger, err := logger.NewLogger(*cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to load logger: %w", err)
	}
	deps.Logger = logger

	db, err := repos.NewStorage(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to DB: %w", err)
	}
	deps.DB = db

	if err := db.UpMigrations(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	deps.JWTService = jwt.NewJWTService(cfg.JWT.Secret, cfg.JWT.Expiration)

	deps.initRepositories()

	deps.initServices()

	deps.initHandlers()

	deps.initRouter()

	return deps, nil
}

func (d *Dependencies) initRepositories() {
	d.UsersRepo = users.NewUserRepo(d.DB)
	d.AuthorsRepo = authors.NewAuthorsRepo(d.DB)
	d.BooksRepo = books.NewBooksRepo(d.DB)
}

func (d *Dependencies) initServices() {
	d.UsersService = usersService.NewUsersService(d.UsersRepo)
	d.AuthorsService = authorsService.NewAuthorsService(d.AuthorsRepo)
	d.BooksService = booksService.NewBooksService(d.BooksRepo, d.AuthorsService)
}

func (d *Dependencies) initHandlers() {
	d.AuthHandler = handlers.NewAuthHandler(d.UsersService, d.JWTService, d.Logger)
	d.UsersHandler = handlers.NewUsersHandler(d.UsersService, d.JWTService, d.Logger)
	d.AuthorsHandler = handlers.NewAuthorsHandler(d.AuthorsService, d.JWTService, d.Logger)
	d.BooksHandler = handlers.NewBooksHandler(d.BooksService, d.JWTService, d.Logger)
}

func (d *Dependencies) initRouter() {
	d.Router = api.NewRouter(
		d.AuthHandler,
		d.UsersHandler,
		d.BooksHandler,
		d.AuthorsHandler,
		d.JWTService,
	)
	d.Router.Init()
}

func (d *Dependencies) Run() error {
	log.Println("Starting application")
	return d.Router.Run()
}

func (d *Dependencies) Shutdown() error {
	log.Println("Shutting down application")

	// Закрываем соединение с БД, если есть такой метод
	if d.DB != nil {
		if err := d.DB.DB.Close(); err != nil {
			return fmt.Errorf("failed to close DB connection: %w", err)
		}
	}

	return nil
}
