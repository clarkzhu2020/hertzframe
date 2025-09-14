package migrations

import (
	"gorm.io/gorm"
	"hertzframe/app/models"
)

// Up_Tags creates the tags table
func Up_Tags(db *gorm.DB) error {
	return db.AutoMigrate(&models.Tags{})
}

// Down_Tags drops the tags table
func Down_Tags(db *gorm.DB) error {
	return db.Migrator().DropTable("tags")
}
