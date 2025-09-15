package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Model struct {
	gorm.Model
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`
}

func (m *Model) BeforeCreate(db *gorm.DB) error {
	m.ID = uuid.New()
	return nil
}
