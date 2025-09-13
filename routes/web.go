package routes

import (
	"context"

	"hertzframe/framework/routing"

	happ "github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

// RegisterWebRoutes registers all web routes
func RegisterWebRoutes(router *routing.Router) {
	// Welcome route
	router.GET("/", func(ctx context.Context, c *happ.RequestContext) {
		c.JSON(200, utils.H{
			"message":   "Welcome to HertzFrame!",
			"framework": "HertzFrame",
			"version":   "1.0.0",
		})
	})

	// Example route group
	api := router.Group("/api")
	{
		api.GET("/ping", func(ctx context.Context, c *happ.RequestContext) {
			c.JSON(200, utils.H{
				"message": "pong",
			})
		})
	}
}
