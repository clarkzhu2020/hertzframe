package container

import (
	"sync"
)

var (
	// Global container instance
	instance *Container
	// Mutex for thread safety
	mutex sync.RWMutex
	// Flag to check if container is initialized
	initialized bool
)

// Initialize initializes the global container instance
func Initialize() {
	mutex.Lock()
	defer mutex.Unlock()

	if !initialized {
		instance = NewContainer()
		initialized = true
	}
}

// GetInstance returns the global container instance
func GetInstance() *Container {
	if !initialized {
		Initialize()
	}

	mutex.RLock()
	defer mutex.RUnlock()
	return instance
}

// Bind binds a service to the global container
func Bind(key string, concrete interface{}) {
	GetInstance().Bind(key, concrete)
}

// Singleton binds a service as singleton to the global container
func Singleton(key string, concrete interface{}) {
	GetInstance().Singleton(key, concrete)
}

// Make resolves a service from the global container
func Make(key string) (interface{}, error) {
	return GetInstance().Make(key)
}

// Has checks if a service exists in the global container
func Has(key string) bool {
	return GetInstance().Has(key)
}

// Instance sets a shared instance in the global container
func Instance(key string, instance interface{}) {
	GetInstance().Instance(key, instance)
}
