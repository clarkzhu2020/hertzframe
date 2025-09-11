package migrations

import (
	"gorm.io/gorm"
	"github.com/go-pkgz/migrate/v2/gorm"
)

func init() {
	migrations.Register("20250910143000", &gorm\Migration{
		ID: "20250910143000",
		Up: func(db *gorm.DB) error {
			return db.Exec(`CREATE TABLE users (
				id SERIAL PRIMARY KEY,
				username VARCHAR(255) UNIQUE NOT NULL,
				email VARCHAR(255) UNIQUE NOT NULL,
				password_hash VARCHAR(255) NOT NULL,
				created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
				deleted_at TIMESTAMP WITH TIME ZONE
			)`).Error
		},
		Down: func(db *gorm.DB) error {
			return db.Exec("DROP TABLE users").Error
		},
	}.Register()
}
