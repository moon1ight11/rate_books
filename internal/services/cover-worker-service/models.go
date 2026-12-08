package coverworkerservice

import (
	"time"

	"github.com/google/uuid"
)

type Task struct {
	BookID     uuid.UUID
	Title      string
	AuthorLast string
	Attempt    int
}

type Config struct {
	Workers         int
	DailyLimit      int64
	HTTPTimeout     time.Duration
	OpenLibraryBase string
	GoogleBooksKey  string
	UploadDir       string
}
