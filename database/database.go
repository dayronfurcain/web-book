package database

import (
	"webook/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func NewDatabase() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("store.db"), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	db.AutoMigrate(&models.Book{})

	return db, err
}
