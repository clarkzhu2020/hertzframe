package providers

import (
	"log"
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
	booted    bool
}

// NewServiceProviderManager creates a new service provider manager
func NewServiceProviderManager() *ServiceProviderManager {
	return &ServiceProviderManager{
		providers: make([]ServiceProvider, 0),
	}
}

// Register registers a service provider
func (spm *ServiceProviderManager) Register(provider ServiceProvider) {
	spm.providers = append(spm.providers, provider)
}

// Boot boots all registered service providers
func (spm *ServiceProviderManager) Boot() error {
	if spm.booted {
		return nil
	}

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

	spm.booted = true
	log.Println("Service providers booted successfully")
	return nil
}

// GetProviders returns all registered service providers
func (spm *ServiceProviderManager) GetProviders() []ServiceProvider {
	return spm.providers
}

// IsBooted returns whether the service providers have been booted
func (spm *ServiceProviderManager) IsBooted() bool {
	return spm.booted
}
