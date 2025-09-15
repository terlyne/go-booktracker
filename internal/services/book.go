package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/terlyne/go-booktracker/internal/database"
	"github.com/terlyne/go-booktracker/internal/models"
)

type BookService struct {
	db database.Database
}

func InitBookService(db database.Database) *BookService {
	return &BookService{
		db: db,
	}
}

func (s *BookService) CreateBook(title string, publishedAt time.Time, publisherID uuid.UUID) (*models.Book, error) {
	if publishedAt.After(time.Now()) {
		return nil, errors.New("publication date cannot be in the future")
	}

	_, err := s.db.GetPublisherByID(publisherID)
	if err != nil {
		return nil, errors.New("publisher not found")
	}

	book := &models.Book{
		Title:       title,
		PublishedAt: publishedAt,
		PublisherID: publisherID,
	}

	book, err = s.db.CreateBook(book)
	if err != nil {
		return nil, err
	}

	return book, nil
}

func (s *BookService) GetBookByID(bookID uuid.UUID) (*models.Book, error) {
	book, err := s.db.GetBookByID(bookID)
	if err != nil {
		return nil, err
	}

	return book, nil
}
