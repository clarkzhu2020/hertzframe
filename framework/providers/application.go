package providers

import (
	"hertzframe/framework/config"
)

// ApplicationServiceProvider is the main application service provider
type ApplicationServiceProvider struct {
	config  *config.Config
	manager *ServiceProviderManager
}

// NewApplicationServiceProvider creates a new application service provider
func NewApplicationServiceProvider() *ApplicationServiceProvider {
	return &ApplicationServiceProvider{
		config:  config.GetInstance(),
		manager: NewServiceProviderManager(),
	}
}

// Register registers core service providers
func (asp *ApplicationServiceProvider) Register() error {
	// Register core service providers
	asp.manager.Register(NewConfigServiceProvider())
	asp.manager.Register(NewDatabaseServiceProvider())

	return nil
}

// Boot boots all service providers
func (asp *ApplicationServiceProvider) Boot() error {
	return asp.manager.Boot()
}

// GetManager returns the service provider manager
func (asp *ApplicationServiceProvider) GetManager() *ServiceProviderManager {
	return asp.manager
}
