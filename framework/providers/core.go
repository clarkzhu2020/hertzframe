package providers

import (
	"fmt"
	"hertzframe/config"
	"hertzframe/database"
	"hertzframe/middleware"
)

// Additional imports for core services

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
	// Initialize core service container
	if err := bootstrap.InitContainer(); err != nil {
		return fmt.Errorf("failed to initialize container: %v", err)
	}

	// Bind basic interfaces
	container.Bind[*config.Config](cfg)

	return nil
}

// CoreServiceProvider provides core framework services
type CoreServiceProvider struct {
	BaseProvider
	app *Application
}

// NewCoreServiceProvider creates a new core service provider
func NewCoreServiceProvider(app *Application) *CoreServiceProvider {
	return &CoreServiceProvider{
		app: app,
	}
}

// Register registers core framework services
func (provider *CoreServiceProvider) Register() error {
	// Initialize HTTP kernel
	if err := provider.app.MakeHTTPKernel(); err != nil {
		return fmt.Errorf("failed to initialize HTTP kernel: %v", err)
	}

	// Initialize event dispatcher
	if err := provider.app.InitEvents(); err != nil {
		return fmt.Errorf("failed to initialize event dispatcher: %v", err)
	}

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
