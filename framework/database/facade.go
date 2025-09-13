package database

import (
	"sync"

	"hertzframe/framework/config"

	"gorm.io/gorm"
)

var (
	// Global connection manager instance
	instance *ConnectionManager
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
func GetDefaultConnection() *gorm.DB {
	return GetManager().GetDefaultConnection()
}

// DB returns the default database connection (alias for GetDefaultConnection)
func DB() *gorm.DB {
	return GetDefaultConnection()
}
