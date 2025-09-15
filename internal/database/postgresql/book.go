package postgresql

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/terlyne/go-booktracker/internal/models"
)

func (db *PostgresDB) CreateBook(book *models.Book) (*models.Book, error) {
	result := db.Create(book)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to create book: %w", result.Error)
	}

	return book, nil
}

func (db *PostgresDB) GetBookByID(bookID uuid.UUID) (*models.Book, error) {
	var book models.Book
	result := db.First(&book, bookID)

	if result.Error != nil {
		return nil, errors.New("book not found")
	}

	return &book, nil
}
