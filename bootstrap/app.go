package bootstrap

import (
	"context"
	"fmt"
	"hertzframe/framework/config"

	happ "github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
)

// Application represents the main application instance
type Application struct {
	server *server.Hertz
	config *config.Config
}

// CreateApplication creates a new application instance
func CreateApplication() *Application {
	application := &Application{
		config: config.GetInstance(),
	}

	return application
}

// Start starts the HTTP server
func (app *Application) Start() {
	// Initialize Hertz server
	app.server = server.Default(server.WithHostPorts(app.config.GetString("app.host") + ":" + app.config.GetString("app.port")))

	// Add a simple route for now
	app.server.GET("/", func(ctx context.Context, c *happ.RequestContext) {
		c.JSON(200, map[string]interface{}{
			"message":   "Welcome to HertzFrame!",
			"framework": "HertzFrame",
			"version":   "1.0.0",
		})
	})

	fmt.Printf("HertzFrame server starting on %s:%s\n", app.config.GetString("app.host"), app.config.GetString("app.port"))

	// Start the server
	app.server.Spin()
}
