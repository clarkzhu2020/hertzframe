package providers

import (
	"hertzframe/framework/config"
	"hertzframe/framework/database"
	"hertzframe/framework/middleware"
)

// ConfigServiceProvider provides configuration services
type ConfigServiceProvider struct {
	config *config.Config
}

// NewConfigServiceProvider creates a new config service provider
func NewConfigServiceProvider(cfg *config.Config) *ConfigServiceProvider {
	return &ConfigServiceProvider{
		config: cfg,
	}
}

// Register registers configuration services
func (csp *ConfigServiceProvider) Register() error {
	// Configuration is already initialized in the bootstrap
	// This is just a placeholder for consistency
	return nil
}

// Boot boots the configuration service provider
func (csp *ConfigServiceProvider) Boot() error {
	// Configuration is already initialized in the bootstrap
	// This is just a placeholder for consistency
	return nil
}

// DatabaseServiceProvider provides database services
type DatabaseServiceProvider struct {
	config *config.Config
}

// NewDatabaseServiceProvider creates a new database service provider
func NewDatabaseServiceProvider(cfg *config.Config) *DatabaseServiceProvider {
	return &DatabaseServiceProvider{
		config: cfg,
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
	// Database is already initialized
	// This is just a placeholder for consistency
	return nil
}

// MiddlewareServiceProvider provides middleware services
type MiddlewareServiceProvider struct {
	config *config.Config
}

// NewMiddlewareServiceProvider creates a new middleware service provider
func NewMiddlewareServiceProvider(cfg *config.Config) *MiddlewareServiceProvider {
	return &MiddlewareServiceProvider{
		config: cfg,
	}
}

// Register registers middleware services
func (msp *MiddlewareServiceProvider) Register() error {
	// Initialize middleware manager
	middleware.Initialize()
	return nil
}

// Boot boots the middleware service provider
func (msp *MiddlewareServiceProvider) Boot() error {
	// Middleware is already initialized
	// This is just a placeholder for consistency
	return nil
}
