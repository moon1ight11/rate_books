package config

import (
	"os"
	"strconv"
	"time"
)

func Load() *Config {
	return &Config{
		Env:      getEnv("ENV", "development"),
		LogLevel: getEnv("LOG_LEVEL", "INFO"),
		LogFile:  getEnv("LOG_FILE", "/app/logs/app.log"),

		DBHost:     getEnv("DB_HOST", "postgres"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "ratebooks"),

		JWTSecret:      getEnv("JWT_SECRET", ""),
		BackendPort:    getEnv("BACKEND_PORT", "8080"),
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),

		AdminEmail:    getEnv("ADMIN_EMAIL", ""),
		AdminPassword: getEnv("ADMIN_PASSWORD", ""),

		CoverWorkers:     getEnvInt("COVER_WORKERS", 3),
		CoverDailyLimit:  int64(getEnvInt("COVER_DAILY_LIMIT", 100)),
		CoverHTTPTimeout: getEnvDur("COVER_HTTP_TIMEOUT", 10*time.Second),
		GoogleBooksKey:   getEnv("GOOGLE_BOOKS_API_KEY", ""),

		UploadDir:      getEnv("UPLOAD_DIR", "/app/uploads/covers"),
		AuthorPhotoDir: getEnv("AUTHOR_PHOTO_DIR", "/app/uploads/authors"),
	}
}

func (c *Config) DSN() string {
	return "postgres://" + c.DBUser + ":" + c.DBPassword + "@" + c.DBHost + ":" + c.DBPort + "/" + c.DBName + "?sslmode=disable"
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
func getEnvInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
func getEnvDur(k string, def time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
