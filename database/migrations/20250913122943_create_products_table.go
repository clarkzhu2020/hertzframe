package migrations

import (
	"gorm.io/gorm"
	"hertzframe/app/models"
)

// Up_Products creates the products table
func Up_Products(db *gorm.DB) error {
	return db.AutoMigrate(&models.Products{})
}

// Down_Products drops the products table
func Down_Products(db *gorm.DB) error {
	return db.Migrator().DropTable("products")
}
