package migrations

import (
	"gorm.io/gorm"
)

// Up20250910142010 migration up
func Up20250910142010(db *gorm.DB) error {
	// Add your migration logic here
	// Example:
	// return db.Exec("CREATE TABLE users (...)").Error
	return nil
}

// Down20250910142010 migration down
func Down20250910142010(db *gorm.DB) error {
	// Add your rollback logic here
	// Example:
	// return db.Exec("DROP TABLE users").Error
	return nil
}
