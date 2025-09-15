package postgresql

import (
	"errors"

	"github.com/google/uuid"
	"github.com/terlyne/go-booktracker/internal/models"
)

func (db *PostgresDB) GetPublisherByID(publisherID uuid.UUID) (*models.Publisher, error) {
	var publisher models.Publisher
	result := db.First(&publisher, publisherID)

	if result.Error != nil {
		return nil, errors.New("publisher not found")
	}

	return &publisher, nil
}
