package models

import (
	"time"
)

// Tags represents the Tags model
type Tags struct {
	Id        int       `gorm:"primaryKey;autoIncrement"`
	Name      string    `gorm:"unique"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName returns the table name for the Tags model
func (Tags) TableName() string {
	return "tags"
}
