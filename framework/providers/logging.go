package providers

import (
	"fmt"
	"hertzframe/framework/config"
	"hertzframe/framework/logging"
)

// LoggingServiceProvider provides logging services
type LoggingServiceProvider struct {
	config *config.Config
}

// NewLoggingServiceProvider creates a new logging service provider
func NewLoggingServiceProvider() *LoggingServiceProvider {
	return &LoggingServiceProvider{
		config: config.GetInstance(),
	}
}

// Register registers logging services
func (lsp *LoggingServiceProvider) Register() error {
	// Initialize logging system
	logging.Initialize()
	return nil
}

// Boot boots the logging service provider
func (lsp *LoggingServiceProvider) Boot() error {
	// Log that the logging system is ready
	logging.Info("Logging service provider booted successfully")

	fmt.Println("Logging service provider booted successfully")
	return nil
}
