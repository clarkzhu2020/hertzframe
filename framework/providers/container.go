package providers

import (
	"fmt"
	"hertzframe/framework/config"
	"hertzframe/framework/container"
	"hertzframe/framework/database"
	"hertzframe/framework/http"
	"hertzframe/framework/routing"
)

// ContainerServiceProvider provides container services
type ContainerServiceProvider struct {
	config *config.Config
}

// NewContainerServiceProvider creates a new container service provider
func NewContainerServiceProvider() *ContainerServiceProvider {
	return &ContainerServiceProvider{
		config: config.GetInstance(),
	}
}

// Register registers container services
func (csp *ContainerServiceProvider) Register() error {
	// Initialize container
	container.Initialize()

	// For now, just initialize the container without complex bindings
	// Bindings can be added later when the container system is more mature

	return nil
}

// Boot boots the container service provider
func (csp *ContainerServiceProvider) Boot() error {
	fmt.Println("Container service provider booted successfully")
	return nil
}

// bindCoreServices binds core framework services to the container
func (csp *ContainerServiceProvider) bindCoreServices() {
	// Bind config as singleton
	container.Singleton("config", csp.config)

	// Bind database manager
	container.Bind("database.manager", func() interface{} {
		return database.GetManager()
	})

	// Bind default database connection
	container.Bind("database", func() interface{} {
		db, _ := database.GetDefaultConnection()
		return db
	})

	// Bind HTTP kernel factory
	container.Bind("http.kernel", func() interface{} {
		return http.NewKernel()
	})

	// Bind router factory
	container.Bind("router", func() interface{} {
		kernel := http.NewKernel()
		return routing.NewRouter(nil, kernel)
	})
}
