package migrations

import (
	"gorm.io/gorm"
	"hertzframe/app/models"
)

// Up_Orders creates the orders table
func Up_Orders(db *gorm.DB) error {
	return db.AutoMigrate(&models.Orders{})
}

// Down_Orders drops the orders table
func Down_Orders(db *gorm.DB) error {
	return db.Migrator().DropTable("orders")
}
