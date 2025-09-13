package providers

// This file contains core service provider definitions
// For now, keeping it minimal to avoid dependency issues

// ConfigServiceProvider provides configuration services
type ConfigServiceProvider struct {
	// Implementation details will be added later
}

// NewConfigServiceProvider creates a new config service provider
func NewConfigServiceProvider() *ConfigServiceProvider {
	return &ConfigServiceProvider{}
}

// Register registers configuration services
func (csp *ConfigServiceProvider) Register() error {
	// Implementation will be added later
	return nil
}

// Boot boots the configuration service provider
func (csp *ConfigServiceProvider) Boot() error {
	// Implementation will be added later
	return nil
}
