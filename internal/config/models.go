package config

import "time"

type Config struct {
	Env      string
	LogLevel string
	LogFile  string

	DBHost, DBPort, DBUser, DBPassword, DBName string

	JWTSecret      string
	BackendPort    string
	FrontendOrigin string

	AdminEmail, AdminPassword string

	CoverWorkers     int
	CoverDailyLimit  int64
	CoverHTTPTimeout time.Duration
	GoogleBooksKey   string

	UploadDir      string
	AuthorPhotoDir string
}
