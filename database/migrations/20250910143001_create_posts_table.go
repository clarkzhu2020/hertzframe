package migrations

import (
	"gorm.io/gorm"
)

func init() {
	migrations.Register("20250910143001", &gorm\Migration{
		ID: "20250910143001",
		Up: func(db *gorm.DB) error {
			return db.Exec(`CREATE TABLE posts (
				id SERIAL PRIMARY KEY,
				title VARCHAR(255) NOT NULL,
				content TEXT NOT NULL,
				published_at TIMESTAMP WITH TIME ZONE NOT NULL,
				user_id INTEGER NOT NULL REFERENCES users(id),
				created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
			)`).Error
		},
		Down: func(db *gorm.DB) error {
			return db.Exec("DROP TABLE posts").Error
		},
	}.Register()
}
