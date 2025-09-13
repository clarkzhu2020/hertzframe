package bootstrap

import (
	"context"
	"fmt"
	"hertzframe/app/listeners"
	"hertzframe/database/factories"
	"hertzframe/framework/config"
	"hertzframe/framework/database"
	"hertzframe/framework/events"
	"hertzframe/framework/http"
	"hertzframe/framework/providers"
	"hertzframe/framework/routing"
	"hertzframe/routes"

	happ "github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
)

// Application represents the main application instance
type Application struct {
	server     *server.Hertz
	config     *config.Config
	router     *routing.Router
	httpKernel *http.Kernel
	providers  *providers.ServiceProviderManager
}

// CreateApplication creates a new application instance
func CreateApplication() *Application {
	application := &Application{
		config:    config.GetInstance(),
		providers: providers.NewServiceProviderManager(),
	}

	// Initialize HTTP kernel
	application.httpKernel = http.NewKernel()

	// Initialize Hertz server
	application.server = server.Default(server.WithHostPorts(application.config.GetString("app.host") + ":" + application.config.GetString("app.port")))

	// Initialize router
	application.router = routing.NewRouter(application.server, application.httpKernel)

	// Register service providers
	application.registerProviders()

	// Register routes
	application.registerRoutes()

	return application
}

// registerProviders registers core service providers
func (app *Application) registerProviders() {
	// Register container service provider first
	containerProvider := providers.NewContainerServiceProvider()
	app.providers.Register(containerProvider)

	// Register core service providers
	configProvider := providers.NewConfigServiceProvider()
	app.providers.Register(configProvider)

	// Register database service provider
	databaseProvider := providers.NewDatabaseServiceProvider()
	app.providers.Register(databaseProvider)

	// Register middleware service provider
	middlewareProvider := providers.NewMiddlewareServiceProvider()
	app.providers.Register(middlewareProvider)

	// Register logging service provider
	loggingProvider := providers.NewLoggingServiceProvider()
	app.providers.Register(loggingProvider)

	// Register event service provider
	eventProvider := providers.NewEventServiceProvider()
	app.providers.Register(eventProvider)

	// Register queue service provider
	queueProvider := providers.NewQueueServiceProvider()
	app.providers.Register(queueProvider)

	// Register mail service provider
	mailProvider := providers.NewMailServiceProvider()
	app.providers.Register(mailProvider)

	// Register AI service provider
	aiProvider := providers.NewAIServiceProvider()
	app.providers.Register(aiProvider)

	// Register Redis service provider
	redisProvider := &providers.RedisServiceProvider{}
	app.providers.Register(redisProvider)

	// Boot all providers
	if err := app.providers.Boot(); err != nil {
		fmt.Printf("Error booting service providers: %v\n", err)
	}

	// Initialize database and register factories
	app.initializeDatabase()

	// Register event listeners
	app.registerEventListeners()
}

// registerRoutes registers application routes
func (app *Application) registerRoutes() {
	// Register web routes
	routes.RegisterWebRoutes(app.router)

	// Register API routes
	routes.RegisterAPIRoutes(app.router)

	// Add fallback welcome route if no other routes match root
	app.server.NoRoute(func(ctx context.Context, c *happ.RequestContext) {
		c.JSON(404, map[string]interface{}{
			"error":  "Route not found",
			"path":   string(c.Path()),
			"method": string(c.Method()),
		})
	})
}

// Start starts the HTTP server
func (app *Application) Start() {
	// Dispatch application started event
	events.Dispatch(events.NewSystemEvent(events.ApplicationStarted, "info", "HertzFrame application starting"))

	fmt.Printf("HertzFrame server starting on %s:%s\n", app.config.GetString("app.host"), app.config.GetString("app.port"))

	// Start the server
	app.server.Spin()
}

// GetRouter returns the router instance
func (app *Application) GetRouter() *routing.Router {
	return app.router
}

// GetHttpKernel returns the HTTP kernel instance
func (app *Application) GetHttpKernel() *http.Kernel {
	return app.httpKernel
}

// GetServer returns the Hertz server instance
func (app *Application) GetServer() *server.Hertz {
	return app.server
}

// GetConfig returns the config instance
func (app *Application) GetConfig() *config.Config {
	return app.config
}

// initializeDatabase initializes database and registers factories
func (app *Application) initializeDatabase() {
	// Initialize database system
	database.Initialize()

	// Register model factories
	factories.RegisterFactories()
}

// registerEventListeners registers all application event listeners
func (app *Application) registerEventListeners() {
	// Register application-specific event listeners
	listeners.RegisterListeners()
}
