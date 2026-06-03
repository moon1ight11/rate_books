package authorsService

import (
	"context"
	"fmt"
	"rate_books/internal/api/models"

	"github.com/google/uuid"
)

// добавление автора в БД
func (a *AuthorsService) CreateAuthor(ctx context.Context, author models.AuthorCreate) (uuid.UUID, error) {
	authorId, err := a.authorsRepo.CreateAuthor(
		ctx,
		author.Surname,
		author.Name,
		author.Country,
		author.YearBorn,
		author.Description,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("Error in CreateAuthor: %w", err)
	}

	return authorId, nil
}

// получение автора по id
func (a *AuthorsService) GetAuthorByID(ctx context.Context, authorId uuid.UUID) (models.Author, error) {
	authorRepo, err := a.authorsRepo.GetAuthorByID(ctx, authorId)
	if err != nil {
		return models.Author{}, fmt.Errorf("Error in GetAuthorByID: %w", err)
	}

	var authorApi models.Author
	authorApi.Name = authorRepo.Name
	authorApi.Surname = authorRepo.Surname
	authorApi.Country = authorRepo.Country
	authorApi.YearBorn = authorRepo.YearBorn

	return authorApi, nil
}

// 10 наиболее популярных авторов
func (a *AuthorsService) TenBestAuthors(ctx context.Context) ([]models.GetTopAuthor, error) {
	authorsRepo, err := a.authorsRepo.Get10BestAuthors(ctx)
	if err != nil {
		return nil, fmt.Errorf("Error in TenBestAuthors: %w", err)
	}

	var authorsApi []models.GetTopAuthor

	for i := range authorsRepo {
		var authorApi models.GetTopAuthor

		authorApi.Id = authorsRepo[i].Id
		authorApi.Name = authorsRepo[i].Name
		authorApi.Surname = authorsRepo[i].Surname
		authorApi.Country = authorsRepo[i].Country
		authorApi.YearBorn = authorsRepo[i].YearBorn
		authorApi.SummaryBooks = authorsRepo[i].SummaryBooks

		authorsApi = append(authorsApi, authorApi)
	}

	return authorsApi, nil
}

// получение всех авторов пользователя
func (a *AuthorsService) GetAllUserAuthors(ctx context.Context, userId uuid.UUID) ([]models.Author, error) {
	authorsRepo, err := a.authorsRepo.GetAuthorsByUser(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("Error in GetAllUserAuthors: %w", err)
	}

	var authorsApi []models.Author

	for i := range authorsRepo {
		var authorApi models.Author

		authorApi.Id = authorsRepo[i].ID
		authorApi.Name = authorsRepo[i].Name
		authorApi.Surname = authorsRepo[i].Surname
		authorApi.Country = authorsRepo[i].Country
		authorApi.YearBorn = authorsRepo[i].YearBorn

		authorsApi = append(authorsApi, authorApi)
	}

	return authorsApi, nil
}

// получение всех авторов в системе
func (a *AuthorsService) GetAllAuthors(ctx context.Context) ([]models.Author, error) {
	authorsRepo, err := a.authorsRepo.GetAllAuthors(ctx)
	if err != nil {
		return nil, fmt.Errorf("Error in GetAllAuthors: %w", err)
	}

	var authorsApi []models.Author

	for i := range authorsRepo {
		var authorApi models.Author

		authorApi.Id = authorsRepo[i].ID
		authorApi.Name = authorsRepo[i].Name
		authorApi.Surname = authorsRepo[i].Surname
		authorApi.Country = authorsRepo[i].Country
		authorApi.YearBorn = authorsRepo[i].YearBorn

		authorsApi = append(authorsApi, authorApi)
	}

	return authorsApi, nil
}

// обновление автора
func (a *AuthorsService) UpdateAuthor(ctx context.Context, author models.AuthorUpdate) (models.AuthorCreate, error) {
	// открываем транзакцию
	transaction, err := a.authorsRepo.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.AuthorCreate{}, fmt.Errorf("Error in UpdateAuthor: %w", err)
	}

	// отложенно откатываем транзакцию
	defer transaction.Rollback()

	// обновляем ненулевые поля
	if author.Name != nil {
		err := a.authorsRepo.UpdateAuthorName(ctx, author.Id, *author.Name, transaction)
		if err != nil {
			return models.AuthorCreate{}, fmt.Errorf("Error in UpdateAuthor: %w", err)
		}
	}
	if author.Surname != nil {
		err := a.authorsRepo.UpdateAuthorSurname(ctx, author.Id, *author.Surname, transaction)
		if err != nil {
			return models.AuthorCreate{}, fmt.Errorf("Error in UpdateAuthor: %w", err)
		}
	}
	if author.YearBorn != nil {
		err := a.authorsRepo.UpdateAuthorYearBorn(ctx, author.Id, *author.YearBorn, transaction)
		if err != nil {
			return models.AuthorCreate{}, fmt.Errorf("Error in UpdateAuthor: %w", err)
		}
	}
	if author.Country != nil {
		err := a.authorsRepo.UpdateAuthorCountry(ctx, author.Id, *author.Country, transaction)
		if err != nil {
			return models.AuthorCreate{}, fmt.Errorf("Error in UpdateAuthor: %w", err)
		}
	}
	if author.Description != nil {
		err := a.authorsRepo.UpdateAuthorDescription(ctx, author.Id, *author.Description, transaction)
		if err != nil {
			return models.AuthorCreate{}, fmt.Errorf("Error in UpdateAuthor: %w", err)
		}
	}

	err = transaction.Commit()
	if err != nil {
		return models.AuthorCreate{}, fmt.Errorf("Error in UpdateAuthor: %w", err)
	}

	updatedAuthorRepo, err := a.authorsRepo.GetAuthorByID(ctx, author.Id)
	if err != nil {
		return models.AuthorCreate{}, fmt.Errorf("Error in UpdateAuthor: %w", err)
	}

	var updatedAuthorApi models.AuthorCreate
	updatedAuthorApi.Id = updatedAuthorRepo.ID
	updatedAuthorApi.Name = updatedAuthorRepo.Name
	updatedAuthorApi.Surname = updatedAuthorRepo.Surname
	updatedAuthorApi.Country = updatedAuthorRepo.Country
	updatedAuthorApi.YearBorn = updatedAuthorRepo.YearBorn
	updatedAuthorApi.Description = updatedAuthorRepo.Description

	return updatedAuthorApi, nil
}
