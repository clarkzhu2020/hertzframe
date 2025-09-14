package models

import (
	"time"
)

// Users represents the Users model
type Users struct {
	Id           int    `gorm:"primaryKey"`
	Username     string `gorm:"unique"`
	Email        string `gorm:"unique"`
	PasswordHash string
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName returns the table name for the Users model
func (Users) TableName() string {
	return "users"
}
