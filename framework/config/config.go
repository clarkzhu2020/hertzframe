package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

// Config wraps viper configuration
type Config struct {
	*viper.Viper
}

// Load loads the application configuration
func Load() *Config {
	v := viper.New()

	// Set configuration file settings
	v.SetConfigName("app")
	v.SetConfigType("yaml")
	v.AddConfigPath("./config")

	// Set default values
	setDefaults(v)

	// Enable environment variable support
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read configuration file
	if err := v.ReadInConfig(); err != nil {
		log.Printf("Warning: Could not read config file: %v", err)
	}

	return &Config{Viper: v}
}

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// App defaults
	v.SetDefault("app.name", "HertzFrame")
	v.SetDefault("app.env", "local")
	v.SetDefault("app.debug", true)
	v.SetDefault("app.host", "127.0.0.1")
	v.SetDefault("app.port", "8888")
	v.SetDefault("app.timezone", "UTC")

	// Database defaults
	v.SetDefault("database.default", "sqlite")
	v.SetDefault("database.connections.sqlite.driver", "sqlite")
	v.SetDefault("database.connections.sqlite.database", "storage/database.db")
	v.SetDefault("database.connections.mysql.driver", "mysql")
	v.SetDefault("database.connections.mysql.host", "127.0.0.1")
	v.SetDefault("database.connections.mysql.port", "3306")
	v.SetDefault("database.connections.mysql.database", "hertzframe")
	v.SetDefault("database.connections.mysql.username", "root")
	v.SetDefault("database.connections.mysql.password", "")

	// Logging defaults
	v.SetDefault("logging.default", "single")
	v.SetDefault("logging.channels.single.driver", "single")
	v.SetDefault("logging.channels.single.path", "storage/logs/hertzframe.log")
}
