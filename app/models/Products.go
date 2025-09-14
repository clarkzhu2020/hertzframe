package models

import (
	"time"
)

// Products represents the Products model
type Products struct {
	Id          int `gorm:"primaryKey;autoIncrement"`
	Name        string
	Price       float64
	Description string
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName returns the table name for the Products model
func (Products) TableName() string {
	return "products"
}
