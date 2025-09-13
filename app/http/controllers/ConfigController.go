package controllers

import (
	"context"
	"hertzframe/framework/config"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

type ConfigController struct{}

// Index shows configuration information (similar to Goravel's about command)
func (ctrl *ConfigController) Index(ctx context.Context, c *app.RequestContext) {
	// Get configuration values using different methods to demonstrate usage
	appName := config.GetString("app.name")
	appEnv := config.Env() // Get app environment
	appDebug := config.GetBool("app.debug")
	dbConnection := config.GetString("database.default")

	// Use Goravel-style Env method to get environment variables
	appNameFromEnv := config.Env("APP_NAME", "DefaultApp")
	dbHost := config.Env("DB_HOST", "localhost")
	redisHost := config.Env("REDIS_HOST", "127.0.0.1")

	c.JSON(200, utils.H{
		"status": "ok",
		"config": utils.H{
			"app_name":          appName,
			"app_env":           appEnv,
			"app_debug":         appDebug,
			"db_connection":     dbConnection,
			"app_name_from_env": appNameFromEnv,
			"db_host":           dbHost,
			"redis_host":        redisHost,
		},
		"env_examples": utils.H{
			"message": "These demonstrate Goravel-compatible Env() usage",
			"methods": []string{
				"config.Env() - returns app environment",
				"config.Env(key) - returns env var",
				"config.Env(key, default) - returns env var with default",
			},
		},
	})
}

// Show displays a specific configuration value
func (ctrl *ConfigController) Show(ctx context.Context, c *app.RequestContext) {
	key := c.Param("key")
	if key == "" {
		c.JSON(400, utils.H{
			"error": "Configuration key is required",
		})
		return
	}

	value := config.Get(key)
	exists := config.IsSet(key)

	c.JSON(200, utils.H{
		"key":    key,
		"value":  value,
		"exists": exists,
	})
}
