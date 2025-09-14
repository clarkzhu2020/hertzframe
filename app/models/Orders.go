package models

import (
	"time"
)

// Orders represents the Orders model
type Orders struct {
	Id         int64 `gorm:"primaryKey;autoIncrement"`
	UserId     int
	ProductId  int
	Quantity   int `gorm:"default:1"`
	TotalPrice float64
	Status     string    `gorm:"default:pending"`
	CreatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName returns the table name for the Orders model
func (Orders) TableName() string {
	return "orders"
}
