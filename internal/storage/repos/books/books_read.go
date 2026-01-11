package books

import (
	"fmt"
	"rate_books/internal/storage/repos/models"

	"github.com/google/uuid"
)

// получение одной книги по id
func (db *Repo) GetBookById(bookID uuid.UUID) (GetBook, error) {
	query := `
				SELECT id, title, author_id, genre, year_public, year_read, grade, description
				FROM rate_books.books
				WHERE id = $1
			`
	var book GetBook
	err := db.DB.QueryRow(query, bookID).Scan(
		&book.ID,
		&book.Title,
		&book.AuthorID,
		&book.Genre,
		&book.YearPublic,
		&book.YearRead,
		&book.Grade,
		&book.Description,
	)
	if err != nil {
		return GetBook{}, fmt.Errorf("error in GetBookById query: %w", err)
	}

	return book, nil
}

// получение списка всех книг пользователя
func (db *Repo) GetBooksByUser(userID uuid.UUID) ([]GetBook, error) {
	query := `
				SELECT id, title, author_id, genre, year_public, year_read, grade, description
				FROM rate_books.books
				WHERE owner_id = $1
			`
	var books []GetBook
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("error in GetBooksByUser query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var book GetBook
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.AuthorID,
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
func (db *Repo) GetAllBooks() ([]models.Book, error) {
	query := `
				SELECT *
				FROM rate_books.books
			`
	var books []models.Book
	rows, err := db.DB.Query(query)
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