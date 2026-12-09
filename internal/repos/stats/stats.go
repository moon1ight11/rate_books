package stats

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MyStats struct {
	TotalRead          int                `json:"total_read"`
	TotalWantToRead    int                `json:"total_want_to_read"`
	AvgRating          float64            `json:"avg_rating"`
	BooksByYear        []YearStat         `json:"books_by_year"`
	BooksByGenre       []GenreStat        `json:"books_by_genre"`
	TopAuthorsByCount  []AuthorCountStat  `json:"top_authors_by_count"`
	TopAuthorsByRating []AuthorRatingStat `json:"top_authors_by_rating"`
	BooksByReleaseYear []ReleaseYearStat  `json:"books_by_release_year"`
	OldestBook         *BookBriefStat     `json:"oldest_book"`
	NewestBook         *BookBriefStat     `json:"newest_book"`
}

type YearStat struct {
	Year      int     `json:"year"`
	Count     int     `json:"count"`
	AvgRating float64 `json:"avg_rating"`
}
type GenreStat struct {
	Genre string `json:"genre"`
	Count int    `json:"count"`
}
type AuthorCountStat struct {
	Author string `json:"author"`
	Count  int    `json:"count"`
}
type AuthorRatingStat struct {
	Author    string  `json:"author"`
	AvgRating float64 `json:"avg_rating"`
	Count     int     `json:"count"`
}
type ReleaseYearStat struct {
	Year  int `json:"year"`
	Count int `json:"count"`
}
type BookBriefStat struct {
	Title                string  `json:"title"`
	Author               string  `json:"author"`
	ReleaseDate          *string `json:"release_date"`
	ReleaseDatePrecision *string `json:"release_date_precision,omitempty"`
}

type AdminStats struct {
	TotalUsers     int `json:"total_users"`
	TotalBooks     int `json:"total_books"`
	TotalAuthors   int `json:"total_authors"`
	TotalGenres    int `json:"total_genres"`
	TotalUserBooks int `json:"total_user_books"`
}

type StatsRepo interface {
	GetMyStats(ctx context.Context, userID uuid.UUID) (*MyStats, error)
	GetAdminStats(ctx context.Context) (*AdminStats, error)
}

type statsRepo struct{ pool *pgxpool.Pool }

func NewStatsRepo(pool *pgxpool.Pool) StatsRepo { return &statsRepo{pool: pool} }
