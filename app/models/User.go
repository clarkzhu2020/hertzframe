package models

import (
	"gorm.io/gorm"
	"time"
)

// User represents the User model
type User struct {
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time       `gorm:"autoCreateTime"`
	UpdatedAt time.Time       `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt  `gorm:"index"`

	Username    string     `gorm:"type:varchar(255);unique;not null"`
	Email       string     `gorm:"type:varchar(255);unique;not null"`
	PasswordHash string   `gorm:"type:varchar(255);not null"`

	Posts       []Post     `gorm:"foreignKey:UserID"`
}

// TableName returns the table name for the User model
func (User) TableName() string {
	return "users"
}
