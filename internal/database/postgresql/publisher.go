package postgresql

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/terlyne/go-booktracker/internal/models"
)

func (db *PostgresDB) CreatePublisher(publisher *models.Publisher) (*models.Publisher, error) {
	result := db.Create(publisher)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to create publisher: %w", result.Error)
	}

	return publisher, nil
}

func (db *PostgresDB) GetPublisherByID(publisherID uuid.UUID) (*models.Publisher, error) {
	var publisher models.Publisher
	result := db.First(&publisher, publisherID)

	if result.Error != nil {
		return nil, errors.New("publisher not found")
	}

	return &publisher, nil
}
