package authors

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// получение автора по id
func (db *Repo) GetAuthorByID(ctx context.Context, authorID uuid.UUID) (GetAuthorRepo, error) {
	query := `
				SELECT id, surname, name, country, year_born, description
				FROM rate_books.authors
				WHERE id = $1
			`
	var author GetAuthorRepo
	err := db.DB.QueryRowContext(ctx, query, authorID).Scan(
		&author.ID,
		&author.Surname,
		&author.Name,
		&author.Country,
		&author.YearBorn,
		&author.Description,
	)
	if err != nil {
		return GetAuthorRepo{}, fmt.Errorf("error in GetAuthorByID query: %w", err)
	}

	return author, nil
}

// 10 лучших книг в системе по среднему рейтингу
func (db *Repo) Get10BestAuthors(ctx context.Context) ([]GetTopAuthor, error) {
	query := `
				SELECT 
					a.id,
    				a.surname,
   					a.name,
   					a.country,
    				a.year_born,
    				COUNT(*) AS book_count
				FROM 
    				rate_books.authors a
				INNER JOIN 
    				rate_books.books b ON a.id = b.author_id
				GROUP BY 
    				a.id, a.surname, a.name, a.country, a.year_born
				ORDER BY 
    				book_count DESC,
    				a.surname,
    				a.name
				LIMIT 10;
			`
	var authors []GetTopAuthor
	rows, err := db.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error in Get10BestAuthors query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var author GetTopAuthor
		err := rows.Scan(
			&author.Id,
			&author.Surname,
			&author.Name,
			&author.Country,
			&author.YearBorn,
			&author.SummaryBooks,
		)
		if err != nil {
			return nil, fmt.Errorf("error in Get10BestAuthors scan: %w", err)
		}
		authors = append(authors, author)
	}
	return authors, nil
}

// получение списка всех авторов пользователя
func (db *Repo) GetAuthorsByUser(ctx context.Context, userID uuid.UUID) ([]GetAuthorRepo, error) {
	query := `
				SELECT DISTINCT 
					a.id, 
					a.surname, 
					a.name, 
					a.country, 
					a.year_born, 
					a.description
				FROM rate_books.authors a
				JOIN rate_books.books b ON a.id = b.author_id
				WHERE b.user_id = $1
			`
	var authors []GetAuthorRepo
	rows, err := db.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("error in GetAuthorsByUser query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var author GetAuthorRepo
		err := rows.Scan(
			&author.ID,
			&author.Surname,
			&author.Name,
			&author.Country,
			&author.YearBorn,
			&author.Description,
		)
		if err != nil {
			return nil, fmt.Errorf("error in GetAuthorsByUser scan: %w", err)
		}
		authors = append(authors, author)
	}
	return authors, nil
}

// получение списка всех авторов в базе
func (db *Repo) GetAllAuthors(ctx context.Context) ([]GetAuthorRepo, error) {
	query := `
				SELECT id, surname, name, country, year_born, description
				FROM rate_books.authors
			`
	var authors []GetAuthorRepo
	rows, err := db.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error in GetAllAuthors query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var author GetAuthorRepo
		err := rows.Scan(
			&author.ID,
			&author.Surname,
			&author.Name,
			&author.Country,
			&author.YearBorn,
			&author.Description,
		)
		if err != nil {
			return nil, fmt.Errorf("error in GetAllAuthors scan: %w", err)
		}
		authors = append(authors, author)
	}
	return authors, nil
}
