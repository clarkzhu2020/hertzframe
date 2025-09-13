package database

import (
	"sync"

	"hertzframe/framework/config"

	"gorm.io/gorm"
)

var (
	// Global connection manager instance
	instance *ConnectionManager
	// Global factory manager instance
	factoryManager *ModelFactoryManager
	// Global seeder manager instance
	seederManager *DatabaseSeederManager
	// Mutex for thread safety
	mutex sync.RWMutex
	// Flag to check if manager is initialized
	initialized bool
)

// Initialize initializes the global connection manager instance
func Initialize() {
	mutex.Lock()
	defer mutex.Unlock()

	if !initialized {
		// Initialize config if not already done
		if !config.IsSet("database") {
			config.Initialize()
		}

		instance = NewConnectionManager(config.GetInstance())
		factoryManager = NewFactoryManager()

		// Initialize seeder manager when we have a database connection
		if db, err := instance.Connect(config.GetInstance().GetString("database.default")); err == nil {
			seederManager = NewSeederManager(db)
		}

		initialized = true
	}
}

// GetManager returns the global connection manager instance
func GetManager() *ConnectionManager {
	mutex.RLock()
	defer mutex.RUnlock()

	if !initialized {
		Initialize()
	}

	return instance
}

// Connect establishes a database connection
func Connect(name string) (*gorm.DB, error) {
	return GetManager().Connect(name)
}

// GetConnection returns a database connection by name
func GetConnection(name string) *gorm.DB {
	return GetManager().GetConnection(name)
}

// GetDefaultConnection returns the default database connection
func GetDefaultConnection() (*gorm.DB, error) {
	defaultConn := config.GetInstance().GetString("database.default")
	return GetManager().Connect(defaultConn)
}

// DB returns the default database connection (alias for GetDefaultConnection)
func DB() *gorm.DB {
	db, _ := GetDefaultConnection()
	return db
}

// GetFactoryManager returns the global factory manager
func GetFactoryManager() *ModelFactoryManager {
	if !initialized {
		Initialize()
	}
	mutex.RLock()
	defer mutex.RUnlock()
	return factoryManager
}

// GetSeederManager returns the global seeder manager
func GetSeederManager() *DatabaseSeederManager {
	if !initialized {
		Initialize()
	}
	mutex.RLock()
	defer mutex.RUnlock()
	return seederManager
}

// Factories returns the factory manager for creating test data
func Factories() *ModelFactoryManager {
	return GetFactoryManager()
}

// Seeders returns the seeder manager for seeding database
func Seeders() *DatabaseSeederManager {
	return GetSeederManager()
}
