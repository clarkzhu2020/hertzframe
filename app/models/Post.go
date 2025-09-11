package models

import (
	"time"

	"gorm.io/gorm"
)

// Post represents the Post model
type Post struct {
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`

	Title       string    `gorm:"type:varchar(255);not null"`
	Content     string    `gorm:"type:text;not null"`
	PublishedAt time.Time `gorm:"not null"`

	UserID uint `gorm:"not null;foreignKey:users"`
	User   User `gorm:"foreignKey:UserID"`
}

// TableName returns the table name for the Post model
func (Post) TableName() string {
	return "posts"
}
