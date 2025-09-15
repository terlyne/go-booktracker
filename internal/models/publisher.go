package models

type Publisher struct {
	Model
	OrgName string `gorm:"type:text;uniqueIndex"`
	Address string `gorm:"type:text"`
	Books   []Book
}
