package providers

import (
	"fmt"
	"hertzframe/framework/config"
	"hertzframe/framework/database"
)

// DatabaseServiceProvider provides database services
type DatabaseServiceProvider struct {
	config *config.Config
}

// NewDatabaseServiceProvider creates a new database service provider
func NewDatabaseServiceProvider() *DatabaseServiceProvider {
	return &DatabaseServiceProvider{
		config: config.GetInstance(),
	}
}

// Register registers database services
func (dsp *DatabaseServiceProvider) Register() error {
	// Initialize database manager
	database.Initialize()
	return nil
}

// Boot boots the database service provider
func (dsp *DatabaseServiceProvider) Boot() error {
	// Get default database connection to ensure it's working
	_, err := database.GetDefaultConnection()
	if err != nil {
		return fmt.Errorf("failed to establish database connection: %v", err)
	}

	fmt.Println("Database service provider booted successfully")
	return nil
}
