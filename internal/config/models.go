package config

import "time"

type Config struct {
	Env            string
	JWTSecret      string
	BackendPort    string
	FrontendOrigin string

	LoggerConfig
	DBConfig
	AdminConfig
	CoverBooksWorkerConfig
	DirConfig
}

// конфиг логгера
type LoggerConfig struct {
	LogLevel string
	LogFile  string
}

// конфиг БД
type DBConfig struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

// конфигурация админа приложения
type AdminConfig struct {
	AdminEmail    string
	AdminPassword string
}

// конфигурация для воркера по обложкам
type CoverBooksWorkerConfig struct {
	CoverWorkers     int
	CoverDailyLimit  int64
	CoverHTTPTimeout time.Duration
	GoogleBooksKey   string
}

// конфигурация директорий
type DirConfig struct {
	UploadDir      string
	AuthorPhotoDir string
}
