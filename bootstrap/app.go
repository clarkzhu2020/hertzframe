package bootstrap

import (
	"context"
	"hertzframe/framework/config"
	"hertzframe/framework/database"
	"hertzframe/framework/http"
	"hertzframe/framework/middleware"
	"hertzframe/framework/providers"
	"hertzframe/framework/routing"
	"hertzframe/routes"
	"log"

	happ "github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

// Application represents the main application instance
type Application struct {
	server     *server.Hertz
	config     *config.Config
	router     *routing.Router
	httpKernel *http.Kernel
}

// CreateApplication creates a new application instance
func CreateApplication() *Application {
	// Initialize global config
	config.Initialize()

	// Initialize middleware manager
	middleware.Initialize()

	// Initialize database connection manager
	database.Initialize()

	// Initialize service providers
	appServiceProvider := providers.NewApplicationServiceProvider(config.GetInstance())
	appServiceProvider.Register()
	appServiceProvider.Boot()

	application := &Application{}

	// Load configuration
	application.config = config.GetInstance()

	// Create Hertz server
	application.server = server.Default(
		server.WithHostPorts(application.config.GetString("app.host") + ":" + application.config.GetString("app.port")),
	)

	// Initialize HTTP kernel
	application.httpKernel = http.NewKernel()

	// Initialize router
	application.router = routing.NewRouter(application.server, application.httpKernel)

	// Register middleware
	application.registerMiddleware()

	// Load routes
	application.loadRoutes()

	return application
}

// registerMiddleware registers global middleware
func (application *Application) registerMiddleware() {
	// Add default middleware here
	// Global middleware will be implemented in the middleware system
}

// loadRoutes loads application routes
func (application *Application) loadRoutes() {
	// Load web routes
	application.router.LoadWebRoutes(routes.RegisterWebRoutes)

	// Add default health check route
	application.router.GET("/health", func(ctx context.Context, c *happ.RequestContext) {
		c.JSON(200, utils.H{
			"status":  "ok",
			"message": "HertzFrame is running",
		})
	})
}

// Start starts the application server
func (application *Application) Start() {
	log.Printf("HertzFrame application starting on %s:%s",
		application.config.GetString("app.host"),
		application.config.GetString("app.port"))

	application.server.Spin()
}
