package seeders

import (
	"hertzframe/app/models"
	"hertzframe/framework/database"

	"gorm.io/gorm"
)

// UserSeeder seeds user data
type UserSeeder struct {
	*database.BaseSeeder
}

// NewUserSeeder creates a new user seeder
func NewUserSeeder(db *gorm.DB) *UserSeeder {
	return &UserSeeder{
		BaseSeeder: database.NewBaseSeeder(db),
	}
}

// Run executes the user seeder
func (us *UserSeeder) Run(db *gorm.DB) error {
	// Check if users already exist
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		return nil // Skip seeding if users already exist
	}

	// Create 10 regular users
	_, err := us.Factory.Create("User", 10)
	if err != nil {
		return err
	}

	// Create 2 admin users
	_, err = us.Factory.Create("User", 2, map[string]interface{}{
		"Username": "admin",
		"Email":    "admin@example.com",
		"Name":     "Administrator",
	})
	if err != nil {
		return err
	}

	// Create 5 young users
	factory := database.GetFactoryManager()
	userFactory, exists := factory.GetFactory("User")
	if exists {
		_, err = userFactory.WithState("young").Create(5)
		if err != nil {
			return err
		}
	}

	return nil
}
