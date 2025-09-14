package models

import (
	"time"
)

// Posts represents the Posts model
type Posts struct {
	Title     string
	Content   string
	UserId    int
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName returns the table name for the Posts model
func (Posts) TableName() string {
	return "posts"
}
