package books

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// обновление названия
func (db *Repo) UpdateBookTitle(ctx context.Context, bookID uuid.UUID, title string, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.books
				SET title = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.ExecContext(ctx, query, title, bookID)
	if err != nil {
		return fmt.Errorf("error in UpdateBookTitle query: %w", err)
	}

	return nil
}

// обновление автора
func (db *Repo) UpdateBookAuthor(ctx context.Context, bookID uuid.UUID, authorID uuid.UUID, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.books
				SET author_id = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.ExecContext(ctx, query, authorID, bookID)
	if err != nil {
		return fmt.Errorf("error in UpdateBookAuthor query: %w", err)
	}

	return nil
}

// обновление жанра
func (db *Repo) UpdateBookGenre(ctx context.Context, bookID uuid.UUID, genre string, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.books
				SET genre = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.ExecContext(ctx, query, genre, bookID)
	if err != nil {
		return fmt.Errorf("error in UpdateBookGenre query: %w", err)
	}

	return nil
}

// обновление года выпуска
func (db *Repo) UpdateBookYearPublic(ctx context.Context, bookID uuid.UUID, yearPublic int, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.books
				SET year_public = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.ExecContext(ctx, query, yearPublic, bookID)
	if err != nil {
		return fmt.Errorf("error in UpdateBookYearPublic query: %w", err)
	}

	return nil
}

// обновление года прочтения
func (db *Repo) UpdateBookYearRead(ctx context.Context, bookID uuid.UUID, yearRead int, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.books
				SET year_read = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.ExecContext(ctx, query, yearRead, bookID)
	if err != nil {
		return fmt.Errorf("error in UpdateBookYearRead query: %w", err)
	}

	return nil
}

// обновление оценки
func (db *Repo) UpdateBookGrade(ctx context.Context, bookID uuid.UUID, grade int, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.books
				SET grade = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.ExecContext(ctx, query, grade, bookID)
	if err != nil {
		return fmt.Errorf("error in UpdateBookGrade query: %w", err)
	}

	return nil
}

// обновление описания
func (db *Repo) UpdateBookDescription(ctx context.Context, bookID uuid.UUID, description string, tx *sql.Tx) error {
	query := `
				UPDATE rate_books.books
				SET description = $1, updated_at = NOW()
				WHERE id = $2
			`
	_, err := tx.ExecContext(ctx, query, description, bookID)
	if err != nil {
		return fmt.Errorf("error in UpdateBookDescription query: %w", err)
	}

	return nil
}
