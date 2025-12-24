package services

import (
	"errors"
	"webook/internal/models"
	"webook/internal/repositories"

	"github.com/google/uuid"
)

type BookService interface {
	CreateBook(bookRequest *models.CreateBookRequest) (*models.Book, error)
	DeleteBook(id uuid.UUID) error
	GetAllBooks() ([]*models.Book, error)
	GetBookById(id uuid.UUID) (*models.Book, error)
	UpdateBook(id uuid.UUID, bookRequest *models.UpdateBookRequest) (*models.Book, error)
}

type BookServiceImpl struct {
	bookRepo repositories.BookRepository
}

func NewBookServiceImpl(bookRepo repositories.BookRepository) BookService {
	return &BookServiceImpl{bookRepo: bookRepo}
}

func (s *BookServiceImpl) CreateBook(bookRequest *models.CreateBookRequest) (*models.Book, error) {

	book := &models.Book{
		Title:  bookRequest.Title,
		Author: bookRequest.Author,
	}

	if err := s.bookRepo.Create(book); err != nil {
		return nil, err
	}

	return book, nil
}

func (s *BookServiceImpl) DeleteBook(id uuid.UUID) error {
	return s.bookRepo.Delete(id)
}

func (s *BookServiceImpl) GetAllBooks() ([]*models.Book, error) {
	return s.bookRepo.FindAll()
}

func (s *BookServiceImpl) GetBookById(id uuid.UUID) (*models.Book, error) {
	return s.bookRepo.FindById(id)
}

func (s *BookServiceImpl) UpdateBook(id uuid.UUID, bookRequest *models.UpdateBookRequest) (*models.Book, error) {
	book, err := s.bookRepo.FindById(id)

	if err != nil {
		return nil, errors.New("Movie not found")
	}

	if bookRequest.Title != nil {
		book.Title = *bookRequest.Title
	}

	if bookRequest.Author != nil {
		book.Author = *bookRequest.Author
	}

	return book, s.bookRepo.Update(book)
}
