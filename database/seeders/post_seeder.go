package seeders

import (
	"hertzframe/app/models"
	"hertzframe/framework/database"

	"gorm.io/gorm"
)

// PostSeeder seeds post data
type PostSeeder struct {
	*database.BaseSeeder
}

// NewPostSeeder creates a new post seeder
func NewPostSeeder(db *gorm.DB) *PostSeeder {
	return &PostSeeder{
		BaseSeeder: database.NewBaseSeeder(db),
	}
}

// Run executes the post seeder
func (ps *PostSeeder) Run(db *gorm.DB) error {
	// Check if posts already exist
	var count int64
	db.Model(&models.Post{}).Count(&count)
	if count > 0 {
		return nil // Skip seeding if posts already exist
	}

	// Make sure we have users first
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		// Run user seeder first
		userSeeder := NewUserSeeder(db)
		if err := ps.Call(userSeeder); err != nil {
			return err
		}
	}

	// Create 50 published posts
	factory := database.GetFactoryManager()
	postFactory, exists := factory.GetFactory("Post")
	if exists {
		_, err := postFactory.WithState("published").Create(50)
		if err != nil {
			return err
		}

		// Create 20 draft posts
		_, err = postFactory.WithState("draft").Create(20)
		if err != nil {
			return err
		}
	} else {
		// Fallback to factory manager direct creation
		_, err := ps.Factory.Create("Post", 50, map[string]interface{}{
			"Status": "published",
		})
		if err != nil {
			return err
		}

		_, err = ps.Factory.Create("Post", 20, map[string]interface{}{
			"Status": "draft",
		})
		if err != nil {
			return err
		}
	}

	return nil
}
