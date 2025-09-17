package database

import (
	"github.com/google/uuid"
	"github.com/terlyne/go-booktracker/internal/models"
)

type Database interface {
	MigrateTables() error
	BookRepository
	PublisherRepository
}

type BookRepository interface {
	CreateBook(book *models.Book) (*models.Book, error)
	GetBookByID(bookID uuid.UUID) (*models.Book, error)
}

type PublisherRepository interface {
	GetPublisherByID(publisherID uuid.UUID) (*models.Publisher, error)
	CreatePublisher(publisher *models.Publisher) (*models.Publisher, error)
}
