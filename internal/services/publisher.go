package services

import (
	"github.com/google/uuid"
	"github.com/terlyne/go-booktracker/internal/database"
	"github.com/terlyne/go-booktracker/internal/models"
)

type PublisherService struct {
	db database.Database
}

func InitPublisherService(db database.Database) *PublisherService {
	return &PublisherService{
		db: db,
	}
}

func (s *PublisherService) CreatePublisher(orgName, address string) (*models.Publisher, error) {
	publisher := &models.Publisher{
		OrgName: orgName,
		Address: address,
	}

	publisher, err := s.db.CreatePublisher(publisher)
	if err != nil {
		return nil, err
	}

	return publisher, nil
}

func (s *PublisherService) GetPublisherByID(publisherID uuid.UUID) (*models.Publisher, error) {
	publisher, err := s.db.GetPublisherByID(publisherID)
	if err != nil {
		return nil, err
	}

	return publisher, nil
}
