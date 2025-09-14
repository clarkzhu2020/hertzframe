package migrations

import (
	"gorm.io/gorm"
	"hertzframe/app/models"
)

// Up_Categories creates the categories table
func Up_Categories(db *gorm.DB) error {
	return db.AutoMigrate(&models.Categories{})
}

// Down_Categories drops the categories table
func Down_Categories(db *gorm.DB) error {
	return db.Migrator().DropTable("categories")
}
