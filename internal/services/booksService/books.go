package booksService

import (
	"context"
	"fmt"
	"rate_books/internal/api/models"

	"github.com/google/uuid"
)

// создание книги
func (b *BooksService) CreateBook(ctx context.Context, book models.BookCreate, userId uuid.UUID) (uuid.UUID, error) {
	// проверяем, что существует указанный автор
	_, err := b.authorsService.GetAuthorByID(ctx, book.AuthorId)
	if err != nil {
		return uuid.Nil, fmt.Errorf("Error in CreateBook: %w", err)
	}

	// добавляем книгу
	bookId, err := b.booksRepo.CreateBook(
		ctx,
		book.Title,
		book.AuthorId,
		book.Genre,
		userId,
		book.YearPublic,
		book.YearRead,
		book.Grade,
		book.Description,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("Error in CreateBook: %w", err)
	}

	return bookId, nil
}

// получение одной книги пользователя
func (b *BooksService) GetOneBook(ctx context.Context, bookId uuid.UUID, userId uuid.UUID) (models.GetBook, error) {
	bookRepo, err := b.booksRepo.GetBookById(ctx, bookId, userId)
	if err != nil {
		return models.GetBook{}, fmt.Errorf("Error in GetOneBook: %w", err)
	}

	var bookApi models.GetBook
	bookApi.Id = bookRepo.ID
	bookApi.Title = bookRepo.Title
	bookApi.AuthorName = bookRepo.AuthorName
	bookApi.YearPublic = bookRepo.YearPublic
	bookApi.YearRead = bookRepo.YearRead
	bookApi.Genre = bookRepo.Genre
	bookApi.Description = bookRepo.Description
	bookApi.Grade = bookRepo.Grade

	return bookApi, nil
}

// 10 книг с наивысшим средним рейтингом
func (b *BooksService) TenBestBooks(ctx context.Context) ([]models.GetTopBooks, error) {
	booksRepo, err := b.booksRepo.Get10BestBooks(ctx)
	if err != nil {
		return []models.GetTopBooks{}, fmt.Errorf("Error in TenBestBooks: %w", err)
	}

	var booksApi []models.GetTopBooks

	for i := range booksRepo {
		var bookApi models.GetTopBooks

		bookApi.Title = booksRepo[i].Title
		bookApi.AuthorName = booksRepo[i].AuthorName
		bookApi.YearPublic = booksRepo[i].YearPublic
		bookApi.AverageRate = booksRepo[i].AverageRate
		bookApi.NumReaders = booksRepo[i].NumReaders

		booksApi = append(booksApi, bookApi)
	}

	return booksApi, nil
}

// все книги пользователя
func (b *BooksService) GetAllUserBooks(ctx context.Context, userId uuid.UUID) ([]models.GetBook, error) {
	booksRepo, err := b.booksRepo.GetBooksByUser(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("Error in GetAllUserBooks: %w", err)
	}

	var booksApi []models.GetBook
	for i := range booksRepo {
		var bookApi models.GetBook

		bookApi.Id = booksRepo[i].ID
		bookApi.Title = booksRepo[i].Title
		bookApi.AuthorName = booksRepo[i].AuthorName
		bookApi.YearPublic = booksRepo[i].YearPublic
		bookApi.YearRead = booksRepo[i].YearRead
		bookApi.Genre = booksRepo[i].Genre
		bookApi.Description = booksRepo[i].Description
		bookApi.Grade = booksRepo[i].Grade

		booksApi = append(booksApi, bookApi)
	}

	return booksApi, nil
}

// получение всех книг в системе
func (b *BooksService) GetAllBooks(ctx context.Context) ([]models.BookForAdmin, error) {
	booksRepo, err := b.booksRepo.GetAllBooks(ctx)
	if err != nil {
		return nil, fmt.Errorf("Error in GetAllBooks: %w", err)
	}

	var booksApi []models.BookForAdmin
	for i := range booksRepo {
		var bookApi models.BookForAdmin

		bookApi.Id = booksRepo[i].ID
		bookApi.Title = booksRepo[i].Title
		bookApi.AuthorId = booksRepo[i].AuthorID
		bookApi.YearPublic = booksRepo[i].YearPublic
		bookApi.YearRead = booksRepo[i].YearRead
		bookApi.Genre = booksRepo[i].Genre
		bookApi.Description = booksRepo[i].Description
		bookApi.Grade = booksRepo[i].Grade
		bookApi.CreatedAt = booksRepo[i].CreatedAt
		bookApi.UpdatedAt = booksRepo[i].UpdatedAt

		booksApi = append(booksApi, bookApi)
	}

	return booksApi, nil
}

// обновление книги
func (b *BooksService) UpdateBook(ctx context.Context, book models.UpdateBook, userId uuid.UUID) (models.GetBook, error) {
	// находим книгу по id книги и пользователя, если не совпадает - будет ошибка
	_, err := b.booksRepo.GetBookById(ctx, book.Id, book.UserId)
	if err != nil {
		return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
	}

	// открываем транзакцию
	transaction, err := b.booksRepo.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
	}

	// отложенно откатываем транзакцию
	defer transaction.Rollback()

	// обновляем поля, которые пришли ненулевыми
	if book.Title != nil {
		err := b.booksRepo.UpdateBookTitle(ctx, book.Id, *book.Title, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
		}
	}
	if book.Genre != nil {
		err := b.booksRepo.UpdateBookGenre(ctx, book.Id, *book.Genre, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
		}
	}
	if book.YearPublic != nil {
		err := b.booksRepo.UpdateBookYearPublic(ctx, book.Id, *book.YearPublic, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
		}
	}
	if book.YearRead != nil {
		err := b.booksRepo.UpdateBookYearRead(ctx, book.Id, *book.YearRead, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
		}
	}
	if book.Grade != nil {
		err := b.booksRepo.UpdateBookGrade(ctx, book.Id, *book.Grade, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
		}
	}
	if book.Description != nil {
		err := b.booksRepo.UpdateBookDescription(ctx, book.Id, *book.Description, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
		}
	}
	if book.AuthorId != nil {
		err := b.booksRepo.UpdateBookAuthor(ctx, book.Id, *book.AuthorId, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
		}
	}

	err = transaction.Commit()
	if err != nil {
		return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
	}

	updatedBookRepo, err := b.booksRepo.GetBookById(ctx, book.Id, book.UserId)
	if err != nil {
		return models.GetBook{}, fmt.Errorf("Error in UpdateBook: %w", err)
	}

	var UpdatedBookApi models.GetBook
	UpdatedBookApi.Id = updatedBookRepo.ID
	UpdatedBookApi.Title = updatedBookRepo.Title
	UpdatedBookApi.AuthorName = updatedBookRepo.AuthorName
	UpdatedBookApi.YearPublic = updatedBookRepo.YearPublic
	UpdatedBookApi.YearRead = updatedBookRepo.YearRead
	UpdatedBookApi.Genre = updatedBookRepo.Genre
	UpdatedBookApi.Description = updatedBookRepo.Description
	UpdatedBookApi.Grade = updatedBookRepo.Grade

	return UpdatedBookApi, nil
}

// удаление книги
func (b *BooksService) DeleteBook(ctx context.Context, bookId uuid.UUID, userId uuid.UUID) error {
	// находим книгу
	_, err := b.booksRepo.GetBookById(ctx, bookId, userId)
	if err != nil {
		return fmt.Errorf("Error in DeleteBook: %w", err)
	}

	// удаляем книгу
	err = b.booksRepo.DeleteBook(ctx, bookId)
	if err != nil {
		return fmt.Errorf("Error in DeleteBook: %w", err)
	}

	return nil
}

// удаление книги (для админа)
func (b *BooksService) DeleteAnyBook(ctx context.Context, bookId uuid.UUID) error {
	// удаляем книгу
	err := b.booksRepo.DeleteBook(ctx, bookId)
	if err != nil {
		return fmt.Errorf("Error in DeleteAnyBook: %w", err)
	}

	return nil
}

// обновление книги
func (b *BooksService) UpdateAnyBook(ctx context.Context, book models.UpdateBook) (models.GetBook, error) {
	// находим книгу по id книги и пользователя, если не совпадает - будет ошибка
	_, err := b.booksRepo.GetBookByBookId(ctx, book.Id)
	if err != nil {
		return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
	}

	// открываем транзакцию
	transaction, err := b.booksRepo.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
	}

	// отложенно откатываем транзакцию
	defer transaction.Rollback()

	// обновляем поля, которые пришли ненулевыми
	if book.Title != nil {
		err := b.booksRepo.UpdateBookTitle(ctx, book.Id, *book.Title, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
		}
	}
	if book.Genre != nil {
		err := b.booksRepo.UpdateBookGenre(ctx, book.Id, *book.Genre, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
		}
	}
	if book.YearPublic != nil {
		err := b.booksRepo.UpdateBookYearPublic(ctx, book.Id, *book.YearPublic, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
		}
	}
	if book.YearRead != nil {
		err := b.booksRepo.UpdateBookYearRead(ctx, book.Id, *book.YearRead, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
		}
	}
	if book.Grade != nil {
		err := b.booksRepo.UpdateBookGrade(ctx, book.Id, *book.Grade, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
		}
	}
	if book.Description != nil {
		err := b.booksRepo.UpdateBookDescription(ctx, book.Id, *book.Description, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
		}
	}
	if book.AuthorId != nil {
		err := b.booksRepo.UpdateBookAuthor(ctx, book.Id, *book.AuthorId, transaction)
		if err != nil {
			return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
		}
	}

	err = transaction.Commit()
	if err != nil {
		return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
	}

	updatedBookRepo, err := b.booksRepo.GetBookByBookId(ctx, book.Id)
	if err != nil {
		return models.GetBook{}, fmt.Errorf("Error in UpdateAnyBook: %w", err)
	}

	var UpdatedBookApi models.GetBook
	UpdatedBookApi.Id = updatedBookRepo.ID
	UpdatedBookApi.Title = updatedBookRepo.Title
	UpdatedBookApi.AuthorName = updatedBookRepo.AuthorName
	UpdatedBookApi.YearPublic = updatedBookRepo.YearPublic
	UpdatedBookApi.YearRead = updatedBookRepo.YearRead
	UpdatedBookApi.Genre = updatedBookRepo.Genre
	UpdatedBookApi.Description = updatedBookRepo.Description
	UpdatedBookApi.Grade = updatedBookRepo.Grade

	return UpdatedBookApi, nil
}
