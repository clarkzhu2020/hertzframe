package models

import (
	"gorm.io/gorm"
)

// User represents the User model
type User struct {
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	
	// Add your model fields here
}

// TableName returns the table name for the User model
func (User) TableName() string {
	return "users"
}
