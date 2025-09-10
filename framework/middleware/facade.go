package middleware

import (
	"context"
	"sync"

	happ "github.com/cloudwego/hertz/pkg/app"
)

var (
	// Global middleware manager instance
	instance *Manager
	// Mutex for thread safety
	mutex sync.RWMutex
	// Flag to check if manager is initialized
	initialized bool
)

// Initialize initializes the global middleware manager instance
func Initialize() {
	mutex.Lock()
	defer mutex.Unlock()

	if !initialized {
		instance = NewManager()
		initialized = true

		// Register common middleware
		instance.Register("logging", LoggingMiddleware())
		instance.Register("cors", CORSMiddleware())
		instance.Register("auth", AuthMiddleware())
	}
}

// GetManager returns the global middleware manager instance
func GetManager() *Manager {
	mutex.RLock()
	defer mutex.RUnlock()

	if !initialized {
		Initialize()
	}

	return instance
}

// Register registers a middleware with a name
func Register(name string, middleware Middleware) {
	GetManager().Register(name, middleware)
}

// Get retrieves a middleware by name
func Get(name string) Middleware {
	return GetManager().Get(name)
}

// GetAll retrieves all registered middlewares
func GetAll() map[string]Middleware {
	return GetManager().GetAll()
}

// ConvertToHertzMiddleware converts a named middleware to Hertz's HandlerFunc
func ConvertToHertzMiddlewareByName(name string) happ.HandlerFunc {
	middleware := Get(name)
	if middleware == nil {
		// Return a no-op middleware if not found
		return func(ctx context.Context, c *happ.RequestContext) {
			c.Next(ctx)
		}
	}
	return ConvertToHertzMiddleware(middleware)
}
