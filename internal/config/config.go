package config

import (
	"time"
)

func Load() *Config {
	return &Config{
		Env:            getEnv("ENV", "development"),
		JWTSecret:      getEnv("JWT_SECRET", ""),
		BackendPort:    getEnv("BACKEND_PORT", "8080"),
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),

		LoggerConfig: LoggerConfig{
			LogLevel: getEnv("LOG_LEVEL", "INFO"),
			LogFile:  getEnv("LOG_FILE", "/app/logs/app.log"),
		},

		DBConfig: DBConfig{
			DBHost:     getEnv("DB_HOST", "postgres"),
			DBPort:     getEnv("DB_PORT", "5432"),
			DBUser:     getEnv("DB_USER", "postgres"),
			DBPassword: getEnv("DB_PASSWORD", "postgres"),
			DBName:     getEnv("DB_NAME", "ratebooks"),
		},

		AdminConfig: AdminConfig{
			AdminEmail:    getEnv("ADMIN_EMAIL", ""),
			AdminPassword: getEnv("ADMIN_PASSWORD", ""),
		},

		CoverBooksWorkerConfig: CoverBooksWorkerConfig{
			CoverWorkers:     getEnvInt("COVER_WORKERS", 3),
			CoverDailyLimit:  int64(getEnvInt("COVER_DAILY_LIMIT", 100)),
			CoverHTTPTimeout: getEnvDur("COVER_HTTP_TIMEOUT", 10*time.Second),
			GoogleBooksKey:   getEnv("GOOGLE_BOOKS_API_KEY", ""),
		},

		DirConfig: DirConfig{
			UploadDir:      getEnv("UPLOAD_DIR", "/app/uploads/covers"),
			AuthorPhotoDir: getEnv("AUTHOR_PHOTO_DIR", "/app/uploads/authors"),
		},
	}
}
