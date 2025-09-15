package models

import (
	"time"

	"github.com/google/uuid"
)

type Book struct {
	Model
	Title       string    `gorm:"type:text;uniqueIndex"`
	PublishedAt time.Time `gorm:"type:date"`
	PublisherID uuid.UUID `gorm:"type:uuid"`
	Publisher   Publisher
}
