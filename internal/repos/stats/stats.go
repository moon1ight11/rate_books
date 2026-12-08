package stats

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MyStats struct {
	TotalRead          int
	TotalWantToRead    int
	AvgRating          float64
	BooksByYear        []YearStat
	BooksByGenre       []GenreStat
	TopAuthorsByCount  []AuthorCountStat
	TopAuthorsByRating []AuthorRatingStat
	BooksByReleaseYear []ReleaseYearStat
	OldestBook         *BookBriefStat
	NewestBook         *BookBriefStat
}

type YearStat struct {
	Year      int
	Count     int
	AvgRating float64
}
type GenreStat struct {
	Genre string
	Count int
}
type AuthorCountStat struct {
	Author string
	Count  int
}
type AuthorRatingStat struct {
	Author    string
	AvgRating float64
	Count     int
}
type ReleaseYearStat struct {
	Year  int
	Count int
}
type BookBriefStat struct {
	Title       string
	Author      string
	ReleaseDate *string
}

type AdminStats struct {
	TotalUsers     int
	TotalBooks     int
	TotalAuthors   int
	TotalGenres    int
	TotalUserBooks int
}

type StatsRepo interface {
	GetMyStats(ctx context.Context, userID uuid.UUID) (*MyStats, error)
	GetAdminStats(ctx context.Context) (*AdminStats, error)
}

type statsRepo struct{ pool *pgxpool.Pool }

func NewStatsRepo(pool *pgxpool.Pool) StatsRepo { return &statsRepo{pool: pool} }
