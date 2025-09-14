package migrations

import (
	"gorm.io/gorm"
	"hertzframe/app/models"
)

// Up_Posts creates the posts table
func Up_Posts(db *gorm.DB) error {
	return db.AutoMigrate(&models.Posts{})
}

// Down_Posts drops the posts table
func Down_Posts(db *gorm.DB) error {
	return db.Migrator().DropTable("posts")
}
