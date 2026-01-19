package books

import (
	"fmt"
	"rate_books/internal/api/models"

	"github.com/google/uuid"
)

// 10 книг с наивысшим средним рейтингом
func (b *BooksService) TenBestBooks() ([]models.GetTopBook, error) {
	booksRepo, err := b.booksRepo.Get10BestBooks()
	if err != nil {
		return []models.GetTopBook{}, err
	}

	var booksApi []models.GetTopBook

	for i := range booksRepo {
		var bookApi models.GetTopBook

		bookApi.Title = booksRepo[i].Title
		bookApi.AuthorName = booksRepo[i].AuthorName
		bookApi.YearPublic = booksRepo[i].YearPublic
		bookApi.AverageRate = booksRepo[i].AverageRate
		bookApi.NumReaders = booksRepo[i].NumReaders

		booksApi = append(booksApi, bookApi)
	}

	return booksApi, nil
}

// создание книги
func (b *BooksService) CreateBook(book models.BookCreate, userId uuid.UUID) (uuid.UUID, error) {
	// проверяем, что существует указанный автор
	_, err := b.AuthorsService.GetAuthorByID(book.Author_id)
	if err != nil {
		return uuid.Nil, err
	}

	// добавляем книгу
	bookId, err := b.booksRepo.CreateBook(
		book.Title,
		book.Author_id,
		book.Genre,
		userId,
		book.YearPublic,
		book.YearRead,
		book.Grade,
		book.Description,
	)
	if err != nil {
		return uuid.Nil, err
	}

	return bookId, nil
}

// все книги пользователя
func (b *BooksService) GetAllUserBooks(userId uuid.UUID) ([]models.GetBooks, error) {
	booksRepo, err := b.booksRepo.GetBooksByUser(userId)
	if err != nil {
		return nil, err
	}

	var booksApi []models.GetBooks
	for i := range booksRepo {
		var bookApi models.GetBooks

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

// получение одной книги пользователя
func (b *BooksService) GetOneBook(bookId uuid.UUID, userId uuid.UUID) (models.GetBooks, error) {
	bookRepo, err := b.booksRepo.GetBookById(bookId, userId)
	if err != nil {
		return models.GetBooks{}, err
	}

	var bookApi models.GetBooks
	bookApi.Title = bookRepo.Title
	bookApi.AuthorName = bookRepo.AuthorName
	bookApi.YearPublic = bookRepo.YearPublic
	bookApi.YearRead = bookRepo.YearRead
	bookApi.Genre = bookRepo.Genre
	bookApi.Description = bookRepo.Description
	bookApi.Grade = bookRepo.Grade

	return bookApi, nil
}

// обновление книги
func (b *BooksService) UpdateBook(book models.UpdateBook, userId uuid.UUID) (models.GetBooks, error) {
	// проверяем, принадлежит ли книга пользователю
	if book.UserId != userId {
		return models.GetBooks{}, fmt.Errorf("book not belong to this user")
	}
	
	// открываем транзакцию
	transaction, err := b.booksRepo.DB.Begin()
	if err != nil {
		return models.GetBooks{}, err
	}

	// отложенно откатываем транзакцию
	defer transaction.Rollback()

	// обновляем поля, которые пришли ненулевыми
	if book.Title != nil {
		err := b.booksRepo.UpdateBookTitle(book.Id, *book.Title, transaction)
		if err != nil {
			return models.GetBooks{}, err
		}
	}
	if book.Genre != nil {
		err := b.booksRepo.UpdateBookGenre(book.Id, *book.Genre, transaction)
		if err != nil {
			return models.GetBooks{}, err
		}
	}
	if book.YearPublic != nil {
		err := b.booksRepo.UpdateBookYearPublic(book.Id, *book.YearPublic, transaction)
		if err != nil {
			return models.GetBooks{}, err
		}
	}
	if book.YearRead != nil {
		err := b.booksRepo.UpdateBookYearRead(book.Id, *book.YearRead, transaction)
		if err != nil {
			return models.GetBooks{}, err
		}
	}
	if book.Grade != nil {
		err := b.booksRepo.UpdateBookGrade(book.Id, *book.Grade, transaction)
		if err != nil {
			return models.GetBooks{}, err
		}
	}
	if book.Description != nil {
		err := b.booksRepo.UpdateBookDescription(book.Id, *book.Description, transaction)
		if err != nil {
			return models.GetBooks{}, err
		}
	}
	if book.AuthorId != nil {
		err := b.booksRepo.UpdateBookAuthor(book.Id, *book.AuthorId, transaction)
		if err != nil {
			return models.GetBooks{}, err
		}
	}

	updatedBookRepo, err := b.booksRepo.GetBookById(book.Id, book.UserId)
	if err != nil {
		return models.GetBooks{}, err
	}

	var UpdatedBookApi models.GetBooks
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
func (b *BooksService) DeleteBook(bookId uuid.UUID, userId uuid.UUID) error {
	// находим книгу
	_, err := b.booksRepo.GetBookById(bookId, userId)
	if err != nil {
		return err
	}

	// удаляем книгу
	err = b.booksRepo.DeleteBook(bookId)
	if err != nil {
		return err
	}

	return nil
}