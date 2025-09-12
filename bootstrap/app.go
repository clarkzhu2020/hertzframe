package bootstrap

import (
	"config"
	"framework/providers"

	"github.com/cloudwego/hertz/pkg/app/server"
)

// Application represents the main application instance
type Application struct {
	server     *server.Hertz
	config     config.Configurator
	router     providers.Router
	httpKernel providers.Kernel
}

// CreateApplication creates a new application instance
func CreateApplication() *Application {
	application := &Application{
		config: config.GetInstance(),
	}

	return application
}
