package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"rate_books/internal/api"
	"rate_books/internal/api/handlers"
	"rate_books/internal/config"
	"rate_books/internal/repos/authors"
	"rate_books/internal/repos/books"
	"rate_books/internal/repos/covers"
	"rate_books/internal/repos/db"
	"rate_books/internal/repos/genres"
	"rate_books/internal/repos/stats"
	"rate_books/internal/repos/users"
	coverworkerservice "rate_books/internal/services/cover-worker-service"
	servicescontainer "rate_books/internal/services/services-container"
	"rate_books/pkg/logger"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// @title           Rate Books API
// @version         1.0
// @description     REST API сервиса Rate Books.
// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey CookieAuth
// @in              cookie
// @name            access_token
func main() {
	cfg := config.Load()
	logger.Init(cfg.LogLevel, cfg.LogFile)
	log := logger.With("component", "main")

	if cfg.JWTSecret == "" || len(cfg.JWTSecret) < 32 {
		log.Error("JWT_SECRET must be set and >= 32 chars")
		os.Exit(1)
	}

	if err := db.Migrate(cfg.DSN()); err != nil {
		log.Error("migrate failed", "err", err.Error())
		os.Exit(1)
	}
	pool, err := db.Connect(context.Background(), cfg.DSN())
	if err != nil {
		log.Error("db connect failed", "err", err.Error())
		os.Exit(1)
	}
	defer pool.Close()

	if cfg.AdminEmail != "" && cfg.AdminPassword != "" {
		seedAdmin(pool, cfg.AdminEmail, cfg.AdminPassword)
	}

	repos := &servicescontainer.Repos{
		Users:      users.NewUserRepo(pool),
		Genres:     genres.NewGenreRepo(pool),
		Authors:    authors.NewAuthorRepo(pool),
		Books:      books.NewBookRepo(pool),
		BookGenres: books.NewBookGenreRepo(pool),
		Covers:     covers.NewCoverRepo(pool),
		UserBooks:  users.NewUserBookRepo(pool),
		Stats:      stats.NewStatsRepo(pool),
		Tx:         db.NewTxManager(pool),
	}

	cw := coverworkerservice.New(coverworkerservice.Config{
		Workers:        cfg.CoverWorkers,
		DailyLimit:     cfg.CoverDailyLimit,
		HTTPTimeout:    cfg.CoverHTTPTimeout,
		GoogleBooksKey: cfg.GoogleBooksKey,
		UploadDir:      cfg.UploadDir,
	}, repos.Covers)

	svc := servicescontainer.New(repos, cfg.JWTSecret, cw, cfg.UploadDir, cfg.AuthorPhotoDir)
	h := handlers.New(svc)
	h.Health = handlers.NewHealthHandler(pool)

	r := api.New(api.Deps{
		Handlers:       h,
		JWT:            svc.Auth,
		Frontend:       cfg.FrontendOrigin,
		UploadDir:      cfg.UploadDir,
		AuthorPhotoDir: cfg.AuthorPhotoDir,
		DevMode:        cfg.Env == "development",
	})

	srv := &http.Server{
		Addr:              ":" + cfg.BackendPort,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cw.Stop(ctx)
		_ = srv.Shutdown(ctx)
	}()

	log.Info("server starting", "addr", srv.Addr, "env", cfg.Env)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("server stopped", "err", err.Error())
		os.Exit(1)
	}
	log.Info("server stopped gracefully")
}

func seedAdmin(pool *pgxpool.Pool, email, password string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var exists bool
	_ = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
	if exists {
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 12)
	username := "admin"
	_, err := pool.Exec(ctx, `
		INSERT INTO users (id, username, email, password_hash, is_admin)
		VALUES ($1, $2, $3, $4, TRUE)`,
		uuid.New(), username, email, string(hash))
	if err != nil {
		logger.With("component", "seed").Warn("admin seed failed", "err", err.Error())
		return
	}
	logger.With("component", "seed").Info("admin created", "email", email)
}
