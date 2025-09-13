package providers

import (
	"fmt"
	"hertzframe/app/http/middleware"
	"hertzframe/framework/config"
	frameworkMiddleware "hertzframe/framework/middleware"
)

// MiddlewareServiceProvider provides middleware services
type MiddlewareServiceProvider struct {
	config *config.Config
}

// NewMiddlewareServiceProvider creates a new middleware service provider
func NewMiddlewareServiceProvider() *MiddlewareServiceProvider {
	return &MiddlewareServiceProvider{
		config: config.GetInstance(),
	}
}

// Register registers middleware services
func (msp *MiddlewareServiceProvider) Register() error {
	// Initialize middleware manager
	frameworkMiddleware.Initialize()
	return nil
}

// Boot boots the middleware service provider
func (msp *MiddlewareServiceProvider) Boot() error {
	// Register application middleware
	manager := frameworkMiddleware.GetManager()

	// Register Auth middleware
	authMiddleware := middleware.NewAuth()
	manager.Register("auth", authMiddleware)

	fmt.Println("Middleware service provider booted successfully")
	return nil
}
