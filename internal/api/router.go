package api

import (
	"net/http"
	"path/filepath"
	"rate_books/internal/api/handlers"
	"rate_books/internal/api/middlewares"
	"regexp"

	"github.com/go-chi/chi/v5"
)

var (
	coverNameRe       = regexp.MustCompile(`^[a-f0-9-]+\.jpg$`)
	authorPhotoNameRe = regexp.MustCompile(`^[a-f0-9-]+\.jpg$`)
)

type Deps struct {
	Handlers       *handlers.Handlers
	JWT            middlewares.JWTProvider
	Frontend       string
	UploadDir      string
	AuthorPhotoDir string
	DevMode        bool
}

func New(d Deps) http.Handler {
	r := chi.NewRouter()

	r.Use(middlewares.RequestID)
	r.Use(middlewares.Logger)
	r.Use(middlewares.Recoverer)
	r.Use(middlewares.CORS(d.Frontend))

	r.Get("/health", d.Handlers.Health.Health)

	r.Route("/api/auth", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(middlewares.CSRF(csrfExempt))
			r.Post("/register", d.Handlers.Auth.Register)
			r.Post("/login", d.Handlers.Auth.Login)
		})
		r.Group(func(r chi.Router) {
			r.Use(middlewares.Auth(d.JWT))
			r.Use(middlewares.RequireAuth)
			r.Use(middlewares.CSRF(csrfExempt))
			r.Post("/logout", d.Handlers.Auth.Logout)
			r.Put("/password", d.Handlers.Auth.ChangePassword)
		})
	})

	r.Route("/api", func(r chi.Router) {
		r.Use(middlewares.Auth(d.JWT))
		r.Use(middlewares.RequireAuth)
		r.Use(middlewares.CSRF(csrfExempt))

		r.Get("/users/me", d.Handlers.Users.GetMe)
		r.Put("/users/me", d.Handlers.Users.UpdateMe)
		r.Delete("/users/me", d.Handlers.Users.DeleteMe)

		r.Get("/my-books", d.Handlers.MyBooks.List)
		r.Post("/my-books", d.Handlers.MyBooks.Add)
		r.Get("/my-books/stats", d.Handlers.MyBooks.Stats)
		r.Get("/my-books/{id}", d.Handlers.MyBooks.Get)
		r.Put("/my-books/{id}", d.Handlers.MyBooks.Update)
		r.Delete("/my-books/{id}", d.Handlers.MyBooks.Delete)

		r.Get("/authors", d.Handlers.Authors.List)
		r.Post("/authors", d.Handlers.Authors.Create)
		r.Get("/authors/{id}", d.Handlers.Authors.Get)
		r.Get("/authors/{id}/books", d.Handlers.Authors.ListBooks)

		r.Get("/books", d.Handlers.Books.List)
		r.Post("/books", d.Handlers.Books.Create)
		r.Get("/books/{id}", d.Handlers.Books.Get)

		r.Get("/genres", d.Handlers.Genres.List)
		r.Post("/genres", d.Handlers.Genres.Create)

		r.Get("/covers/{book_id}", d.Handlers.Covers.Get)
		r.Get("/covers/{book_id}/candidates", d.Handlers.Covers.Candidates)

		r.Group(func(r chi.Router) {
			r.Use(middlewares.RequireAdmin)

			r.Get("/users", d.Handlers.Users.List)
			r.Delete("/users/{id}", d.Handlers.Users.AdminDelete)

			r.Put("/authors/{id}", d.Handlers.Authors.Update)
			r.Delete("/authors/{id}", d.Handlers.Authors.Delete)
			r.Post("/authors/{id}/photo", d.Handlers.Authors.UploadPhoto)
			r.Delete("/authors/{id}/photo", d.Handlers.Authors.DeletePhoto)
			r.Post("/authors/merge", d.Handlers.Authors.Merge)

			r.Put("/books/{id}", d.Handlers.Books.Update)
			r.Delete("/books/{id}", d.Handlers.Books.Delete)
			r.Post("/books/merge", d.Handlers.Books.MergeBooks)

			r.Put("/genres/{id}", d.Handlers.Genres.Update)
			r.Delete("/genres/{id}", d.Handlers.Genres.Delete)

			r.Post("/covers/{book_id}", d.Handlers.Covers.Upload)
			r.Delete("/covers/{book_id}", d.Handlers.Covers.Delete)
			r.Post("/covers/{book_id}/candidates/{idx}/select", d.Handlers.Covers.SelectCandidate)

			r.Get("/admin/stats", d.Handlers.Admin.Stats)
		})
	})

	r.Get("/uploads/covers/{filename}", func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "filename")
		if !coverNameRe.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		full := filepath.Join(d.UploadDir, name)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFile(w, r, full)
	})

	r.Get("/uploads/authors/{filename}", func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "filename")
		if !authorPhotoNameRe.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		full := filepath.Join(d.AuthorPhotoDir, name)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFile(w, r, full)
	})

	r.Get("/static/placeholder.jpg", func(w http.ResponseWriter, r *http.Request) {
		ServePlaceholder(w, r)
	})

	if d.DevMode {
		mountSwagger(r)
	}

	return r
}

func csrfExempt(path string) bool {
	switch path {
	case "/api/auth/register", "/api/auth/login":
		return true
	}
	return false
}

func mountSwagger(r chi.Router) {
	// Swagger UI подключается отдельным слоем в окружении разработки.
}
