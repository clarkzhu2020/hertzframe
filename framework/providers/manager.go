package providers

import (
	"log"

	"hertzframe/framework/config"
)

// ServiceProvider defines the interface for service providers
type ServiceProvider interface {
	// Register registers services
	Register() error

	// Boot boots the service provider
	Boot() error
}

// ServiceProviderManager manages service providers
type ServiceProviderManager struct {
	providers []ServiceProvider
	config    *config.Config
}

// NewServiceProviderManager creates a new service provider manager
func NewServiceProviderManager(cfg *config.Config) *ServiceProviderManager {
	return &ServiceProviderManager{
		providers: make([]ServiceProvider, 0),
		config:    cfg,
	}
}

// Register registers a service provider
func (spm *ServiceProviderManager) Register(provider ServiceProvider) {
	spm.providers = append(spm.providers, provider)
}

// Boot boots all registered service providers
func (spm *ServiceProviderManager) Boot() error {
	log.Println("Booting service providers...")

	for _, provider := range spm.providers {
		if err := provider.Register(); err != nil {
			return err
		}
	}

	for _, provider := range spm.providers {
		if err := provider.Boot(); err != nil {
			return err
		}
	}

	log.Println("Service providers booted successfully")
	return nil
}

// GetProviders returns all registered service providers
func (spm *ServiceProviderManager) GetProviders() []ServiceProvider {
	return spm.providers
}
