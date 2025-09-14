package migrations

import (
	"hertzframe/app/models"

	"gorm.io/gorm"
)

// Up_Users creates the users table
func Up_Users(db *gorm.DB) error {
	return db.AutoMigrate(&models.Users{})
}

// Down_Users drops the users table
func Down_Users(db *gorm.DB) error {
	return db.Migrator().DropTable("users")
}
