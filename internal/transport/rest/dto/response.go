package dto

import (
	"time"

	"github.com/google/uuid"
)

type BookResponse struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	PublishedAt time.Time `json:"published_at"`
	PublisherID uuid.UUID `json:"publisher_id"`
}

type PublisherResponse struct {
	ID      uuid.UUID `json:"id"`
	OrgName string    `json:"org_name"`
	Address string    `json:"address"`
}
