package repositories

import (
	"webook/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BookRepository interface {
	Create(book *models.Book) error
	Delete(id uuid.UUID) error
	FindAll() ([]*models.Book, error)
	FindById(id uuid.UUID) (*models.Book, error)
	Update(book *models.Book) error
}

type BookRepositoryImpl struct {
	db *gorm.DB
}

func NewBookRepositoryImpl(db *gorm.DB) BookRepository {
	return &BookRepositoryImpl{db: db}
}

func (r *BookRepositoryImpl) Create(book *models.Book) error {
	return r.db.Create(book).Error
}

func (r *BookRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(models.Book{}, id).Error
}

func (r *BookRepositoryImpl) FindAll() ([]*models.Book, error) {
	var books []*models.Book
	if err := r.db.Find(&books).Error; err != nil {
		return nil, err
	}

	return books, nil
}

func (r *BookRepositoryImpl) FindById(id uuid.UUID) (*models.Book, error) {
	book := new(models.Book)
	if err := r.db.First(book, id).Error; err != nil {
		return nil, err
	}

	return book, nil
}

func (r *BookRepositoryImpl) Update(book *models.Book) error {
	return r.db.Save(book).Error
}
