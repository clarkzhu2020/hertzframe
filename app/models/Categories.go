package models

import (
	"time"
)

// Categories represents the Categories model
type Categories struct {
	Id          int    `gorm:"primaryKey;autoIncrement"`
	Name        string `gorm:"unique"`
	Description string
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName returns the table name for the Categories model
func (Categories) TableName() string {
	return "categories"
}
