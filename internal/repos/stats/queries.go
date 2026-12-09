package stats

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"rate_books/internal/repos/db"
)

func (r *statsRepo) conn(ctx context.Context) db.Querier {
	return db.Conn(ctx, r.pool)
}

func (r *statsRepo) GetMyStats(ctx context.Context, userID uuid.UUID) (*MyStats, error) {
	s := &MyStats{}

	// Базовые счётчики
	const baseQ = `
		SELECT
			COUNT(*) FILTER (WHERE status = 'read'),
			COUNT(*) FILTER (WHERE status = 'want_to_read'),
			COALESCE(AVG(rating) FILTER (WHERE status = 'read' AND rating IS NOT NULL), 0)
		FROM user_books
		WHERE user_id = $1 AND deleted_at IS NULL`
	if err := r.conn(ctx).QueryRow(ctx, baseQ, userID).Scan(
		&s.TotalRead, &s.TotalWantToRead, &s.AvgRating,
	); err != nil {
		return nil, err
	}

	// По годам прочтения
	rows, err := r.conn(ctx).Query(ctx, `
		SELECT EXTRACT(YEAR FROM read_date)::int AS y, COUNT(*),
		       COALESCE(AVG(rating),0)
		FROM user_books
		WHERE user_id = $1 AND deleted_at IS NULL
		  AND status = 'read' AND read_date IS NOT NULL
		GROUP BY y ORDER BY y`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var v YearStat
		if err := rows.Scan(&v.Year, &v.Count, &v.AvgRating); err != nil {
			rows.Close()
			return nil, err
		}
		s.BooksByYear = append(s.BooksByYear, v)
	}
	rows.Close()

	// По жанрам
	rows, err = r.conn(ctx).Query(ctx, `
		SELECT g.name, COUNT(DISTINCT ub.id)
		FROM user_books ub
		JOIN book_genres bg ON bg.book_id = ub.book_id
		JOIN genres g       ON g.id = bg.genre_id
		WHERE ub.user_id = $1 AND ub.deleted_at IS NULL
		GROUP BY g.name ORDER BY COUNT(DISTINCT ub.id) DESC`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var v GenreStat
		if err := rows.Scan(&v.Genre, &v.Count); err != nil {
			rows.Close()
			return nil, err
		}
		s.BooksByGenre = append(s.BooksByGenre, v)
	}
	rows.Close()

	// Топ авторов по количеству
	rows, err = r.conn(ctx).Query(ctx, `
		SELECT a.last_name, COUNT(DISTINCT ub.id)
		FROM user_books ub
		JOIN books b   ON b.id = ub.book_id
		JOIN authors a ON a.id = b.author_id
		WHERE ub.user_id = $1 AND ub.deleted_at IS NULL
		GROUP BY a.last_name
		ORDER BY COUNT(DISTINCT ub.id) DESC, a.last_name ASC
		LIMIT 10`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var v AuthorCountStat
		if err := rows.Scan(&v.Author, &v.Count); err != nil {
			rows.Close()
			return nil, err
		}
		s.TopAuthorsByCount = append(s.TopAuthorsByCount, v)
	}
	rows.Close()

	// Топ авторов по средней оценке
	rows, err = r.conn(ctx).Query(ctx, `
		SELECT a.last_name, AVG(ub.rating), COUNT(*)
		FROM user_books ub
		JOIN books b   ON b.id = ub.book_id
		JOIN authors a ON a.id = b.author_id
		WHERE ub.user_id = $1 AND ub.deleted_at IS NULL
		  AND ub.status = 'read' AND ub.rating IS NOT NULL
		GROUP BY a.last_name
		ORDER BY AVG(ub.rating) DESC, a.last_name ASC
		LIMIT 10`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var v AuthorRatingStat
		if err := rows.Scan(&v.Author, &v.AvgRating, &v.Count); err != nil {
			rows.Close()
			return nil, err
		}
		s.TopAuthorsByRating = append(s.TopAuthorsByRating, v)
	}
	rows.Close()

	// По годам выпуска
	rows, err = r.conn(ctx).Query(ctx, `
		SELECT EXTRACT(YEAR FROM b.release_date)::int AS y, COUNT(*)
		FROM user_books ub
		JOIN books b ON b.id = ub.book_id
		WHERE ub.user_id = $1 AND ub.deleted_at IS NULL
		  AND b.release_date IS NOT NULL
		GROUP BY y ORDER BY y`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var v ReleaseYearStat
		if err := rows.Scan(&v.Year, &v.Count); err != nil {
			rows.Close()
			return nil, err
		}
		s.BooksByReleaseYear = append(s.BooksByReleaseYear, v)
	}
	rows.Close()

	// Самая старая / новая книга
	oldBook, _ := r.queryExtreme(ctx, userID, "ASC")
	newBook, _ := r.queryExtreme(ctx, userID, "DESC")
	s.OldestBook = oldBook
	s.NewestBook = newBook

	return s, nil
}

func (r *statsRepo) queryExtreme(ctx context.Context, userID uuid.UUID, dir string) (*BookBriefStat, error) {
	q := fmt.Sprintf(`
		SELECT b.title, a.last_name, b.release_date, b.release_date_precision
		FROM user_books ub
		JOIN books b   ON b.id = ub.book_id
		JOIN authors a ON a.id = b.author_id
		WHERE ub.user_id = $1 AND ub.deleted_at IS NULL
		  AND b.release_date IS NOT NULL
		ORDER BY b.release_date %s
		LIMIT 1`, dir)
	var (
		title     string
		author    string
		date      *time.Time
		precision *string
	)
	err := r.conn(ctx).QueryRow(ctx, q, userID).Scan(&title, &author, &date, &precision)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	res := &BookBriefStat{Title: title, Author: author, ReleaseDatePrecision: precision}
	if date != nil {
		s := date.Format("2006-01-02")
		res.ReleaseDate = &s
	}
	return res, nil
}

func (r *statsRepo) GetAdminStats(ctx context.Context) (*AdminStats, error) {
	const q = `
		SELECT
			(SELECT COUNT(*) FROM users),
			(SELECT COUNT(*) FROM books WHERE deleted_at IS NULL),
			(SELECT COUNT(*) FROM authors WHERE deleted_at IS NULL),
			(SELECT COUNT(*) FROM genres),
			(SELECT COUNT(*) FROM user_books WHERE deleted_at IS NULL)`
	s := &AdminStats{}
	err := r.conn(ctx).QueryRow(ctx, q).Scan(
		&s.TotalUsers, &s.TotalBooks, &s.TotalAuthors, &s.TotalGenres, &s.TotalUserBooks,
	)
	return s, err
}
