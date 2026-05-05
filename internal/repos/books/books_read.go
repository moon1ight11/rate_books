package books

import (
	"context"
	"fmt"
	"rate_books/internal/repos/models"

	"github.com/google/uuid"
)

// получение одной книги по id
func (db *Repo) GetBookById(ctx context.Context, bookID uuid.UUID, userId uuid.UUID) (GetBookRepo, error) {
	query := `
				SELECT
					b.id,
    				b.title,
    				CONCAT(a.name, ' ', a.surname) AS author_name,
					b.genre,
    				b.year_public,
					b.year_read,
					b.grade,
					b.description
				FROM 
    				rate_books.books b
				JOIN 
    				rate_books.authors a ON b.author_id = a.id
				WHERE 
    				b.id = $1 AND b.user_id = $2
			`
	var book GetBookRepo
	err := db.DataBase.DB.QueryRowContext(ctx, query, bookID, userId).Scan(
		&book.ID,
		&book.Title,
		&book.AuthorName,
		&book.Genre,
		&book.YearPublic,
		&book.YearRead,
		&book.Grade,
		&book.Description,
	)
	if err != nil {
		return GetBookRepo{}, fmt.Errorf("error in GetBookById query: %w", err)
	}

	return book, nil
}

// 10 лучших книг в системе по среднему рейтингу
func (db *Repo) Get10BestBooks(ctx context.Context) ([]GetTopBook, error) {
	query := `
				SELECT 
    				b.title AS book_title,
    				CONCAT(a.name, ' ', a.surname) AS author_name,
    				b.year_public,
    				ROUND(AVG(b.grade)::numeric, 2) AS average_rating,
    				COUNT(DISTINCT b.user_id) AS number_of_readers
				FROM 
    				rate_books.books b
				JOIN 
    				rate_books.authors a ON b.author_id = a.id
				WHERE 
    				b.year_public IS NOT NULL
				GROUP BY 
    				b.title, a.name, a.surname, b.year_public, a.id
				ORDER BY 
    				average_rating DESC,
    				number_of_readers DESC
				LIMIT 10;
			`
	var books []GetTopBook
	rows, err := db.DataBase.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error in Get10BestBooks query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var book GetTopBook
		err := rows.Scan(
			&book.Title,
			&book.AuthorName,
			&book.YearPublic,
			&book.AverageRate,
			&book.NumReaders,
		)
		if err != nil {
			return nil, fmt.Errorf("error in Get10BestBooks scan: %w", err)
		}
		books = append(books, book)
	}
	return books, nil
}

// получение списка всех книг пользователя
func (db *Repo) GetBooksByUser(ctx context.Context, userID uuid.UUID) ([]GetBookRepo, error) {
	query := `
				SELECT
					b.id,
    				b.title,
    				CONCAT(a.name, ' ', a.surname) AS author_name,
					b.genre,
    				b.year_public,
					b.year_read,
					b.grade,
					b.description
				FROM 
    				rate_books.books b
				JOIN 
    				rate_books.authors a ON b.author_id = a.id
				WHERE 
    				b.user_id = $1
			`
	var books []GetBookRepo
	rows, err := db.DataBase.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("error in GetBooksByUser query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var book GetBookRepo
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.AuthorName,
			&book.Genre,
			&book.YearPublic,
			&book.YearRead,
			&book.Grade,
			&book.Description,
		)
		if err != nil {
			return nil, fmt.Errorf("error in GetBooksByUser scan: %w", err)
		}
		books = append(books, book)
	}
	return books, nil
}

// получение списка всех книг в системе
func (db *Repo) GetAllBooks(ctx context.Context) ([]models.Book, error) {
	query := `
				SELECT *
				FROM rate_books.books
			`
	var books []models.Book
	rows, err := db.DataBase.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error in GetAllBooks query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var book models.Book
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.AuthorID,
			&book.Genre,
			&book.UserID,
			&book.YearPublic,
			&book.YearRead,
			&book.Grade,
			&book.Description,
			&book.CreatedAt,
			&book.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error in GetAllBooks scan: %w", err)
		}
		books = append(books, book)
	}
	return books, nil
}

// получение одной книги по id (ADMIN)
func (db *Repo) GetBookByBookId(ctx context.Context, bookID uuid.UUID) (GetBookRepo, error) {
	query := `
				SELECT
					b.id,
    				b.title,
    				CONCAT(a.name, ' ', a.surname) AS author_name,
					b.genre,
    				b.year_public,
					b.year_read,
					b.grade,
					b.description
				FROM 
    				rate_books.books b
				JOIN 
    				rate_books.authors a ON b.author_id = a.id
				WHERE 
    				b.id = $1
			`
	var book GetBookRepo
	err := db.DataBase.DB.QueryRowContext(ctx, query, bookID).Scan(
		&book.ID,
		&book.Title,
		&book.AuthorName,
		&book.Genre,
		&book.YearPublic,
		&book.YearRead,
		&book.Grade,
		&book.Description,
	)
	if err != nil {
		return GetBookRepo{}, fmt.Errorf("error in GetBookByBookId query: %w", err)
	}

	return book, nil
}
