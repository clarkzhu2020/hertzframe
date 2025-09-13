package seeders

import (
	"hertzframe/framework/database"

	"gorm.io/gorm"
)

// DatabaseSeeder is the main seeder that runs all other seeders
type DatabaseSeeder struct {
	*database.BaseSeeder
}

// NewDatabaseSeeder creates a new database seeder
func NewDatabaseSeeder(db *gorm.DB) *DatabaseSeeder {
	return &DatabaseSeeder{
		BaseSeeder: database.NewBaseSeeder(db),
	}
}

// Run executes all seeders in the correct order
func (ds *DatabaseSeeder) Run(db *gorm.DB) error {
	// Run user seeder first
	userSeeder := NewUserSeeder(db)
	if err := ds.Call(userSeeder); err != nil {
		return err
	}

	// Run post seeder after users
	postSeeder := NewPostSeeder(db)
	if err := ds.Call(postSeeder); err != nil {
		return err
	}

	return nil
}

// RegisterSeeders registers all seeders with the seeder manager
func RegisterSeeders(manager *database.DatabaseSeederManager, db *gorm.DB) {
	manager.Register(NewDatabaseSeeder(db))
	manager.Register(NewUserSeeder(db))
	manager.Register(NewPostSeeder(db))
}
