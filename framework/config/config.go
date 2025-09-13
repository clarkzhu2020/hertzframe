package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// Config wraps viper configuration
type Config struct {
	*viper.Viper
}

// Load loads the application configuration
func Load() *Config {
	// Load .env file first
	loadEnvFile()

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
	// App defaults - use environment variables if available
	v.SetDefault("app.name", getEnvWithDefault("APP_NAME", "HertzFrame"))
	v.SetDefault("app.env", getEnvWithDefault("APP_ENV", "local"))
	v.SetDefault("app.debug", getEnvBoolWithDefault("APP_DEBUG", true))
	v.SetDefault("app.host", getEnvWithDefault("APP_HOST", "127.0.0.1"))
	v.SetDefault("app.port", getEnvWithDefault("APP_PORT", "8888"))
	v.SetDefault("app.timezone", getEnvWithDefault("APP_TIMEZONE", "UTC"))
	v.SetDefault("app.url", getEnvWithDefault("APP_URL", "http://localhost:8888"))
	v.SetDefault("app.key", getEnvWithDefault("APP_KEY", ""))

	// Database defaults - use environment variables if available
	v.SetDefault("database.default", getEnvWithDefault("DB_CONNECTION", "sqlite"))
	v.SetDefault("database.connections.sqlite.driver", "sqlite")
	v.SetDefault("database.connections.sqlite.database", getEnvWithDefault("DB_DATABASE", "storage/database/database.db"))
	v.SetDefault("database.connections.mysql.driver", "mysql")
	v.SetDefault("database.connections.mysql.host", getEnvWithDefault("DB_HOST", "127.0.0.1"))
	v.SetDefault("database.connections.mysql.port", getEnvWithDefault("DB_PORT", "3306"))
	v.SetDefault("database.connections.mysql.database", getEnvWithDefault("DB_DATABASE", "hertzframe"))
	v.SetDefault("database.connections.mysql.username", getEnvWithDefault("DB_USERNAME", "root"))
	v.SetDefault("database.connections.mysql.password", getEnvWithDefault("DB_PASSWORD", ""))

	// Redis defaults
	v.SetDefault("redis.host", getEnvWithDefault("REDIS_HOST", "127.0.0.1"))
	v.SetDefault("redis.port", getEnvWithDefault("REDIS_PORT", "6379"))
	v.SetDefault("redis.password", getEnvWithDefault("REDIS_PASSWORD", ""))
	v.SetDefault("redis.database", getEnvWithDefault("REDIS_DB", "0"))

	// Queue defaults
	v.SetDefault("queue.connection", getEnvWithDefault("QUEUE_CONNECTION", "memory"))
	v.SetDefault("queue.default", getEnvWithDefault("QUEUE_DEFAULT", "default"))

	// Cache defaults
	v.SetDefault("cache.driver", getEnvWithDefault("CACHE_DRIVER", "memory"))
	v.SetDefault("cache.prefix", getEnvWithDefault("CACHE_PREFIX", "hertzframe_cache"))

	// Logging defaults
	v.SetDefault("logging.default", getEnvWithDefault("LOG_CHANNEL", "single"))
	v.SetDefault("logging.channels.single.driver", "single")
	v.SetDefault("logging.channels.single.path", "storage/logs/hertzframe.log")
	v.SetDefault("logging.level", getEnvWithDefault("LOG_LEVEL", "debug"))
	v.SetDefault("logging.days", getEnvWithDefault("LOG_DAYS", "14"))

	// Mail defaults
	v.SetDefault("mail.mailer", getEnvWithDefault("MAIL_MAILER", "smtp"))
	v.SetDefault("mail.host", getEnvWithDefault("MAIL_HOST", "smtp.mailtrap.io"))
	v.SetDefault("mail.port", getEnvWithDefault("MAIL_PORT", "2525"))
	v.SetDefault("mail.username", getEnvWithDefault("MAIL_USERNAME", ""))
	v.SetDefault("mail.password", getEnvWithDefault("MAIL_PASSWORD", ""))
	v.SetDefault("mail.encryption", getEnvWithDefault("MAIL_ENCRYPTION", "tls"))
	v.SetDefault("mail.from.address", getEnvWithDefault("MAIL_FROM_ADDRESS", "hello@example.com"))
	v.SetDefault("mail.from.name", getEnvWithDefault("MAIL_FROM_NAME", getEnvWithDefault("APP_NAME", "HertzFrame")))

	// Session defaults
	v.SetDefault("session.driver", getEnvWithDefault("SESSION_DRIVER", "file"))
	v.SetDefault("session.lifetime", getEnvWithDefault("SESSION_LIFETIME", "120"))
	v.SetDefault("session.encrypt", getEnvWithDefault("SESSION_ENCRYPT", "false"))

	// AI defaults (Eino Integration)
	v.SetDefault("ai.default_model", getEnvWithDefault("AI_DEFAULT_MODEL", "gpt-3.5-turbo"))
	v.SetDefault("ai.model_provider", getEnvWithDefault("AI_MODEL_PROVIDER", "openai"))
	v.SetDefault("ai.api_key", getEnvWithDefault("AI_API_KEY", ""))
	v.SetDefault("ai.api_base", getEnvWithDefault("AI_API_BASE", "https://api.openai.com/v1"))
	v.SetDefault("ai.temperature", getEnvWithDefault("AI_TEMPERATURE", "0.7"))
	v.SetDefault("ai.max_tokens", getEnvWithDefault("AI_MAX_TOKENS", "2048"))
	v.SetDefault("ai.system_prompt", getEnvWithDefault("AI_SYSTEM_PROMPT", "You are a helpful AI assistant."))
	v.SetDefault("ai.max_history", getEnvWithDefault("AI_MAX_HISTORY", "20"))
	v.SetDefault("ai.stream_enabled", getEnvWithDefault("AI_STREAM_ENABLED", "true"))
	v.SetDefault("ai.agent_timeout", getEnvWithDefault("AI_AGENT_TIMEOUT", "30"))
	v.SetDefault("ai.max_iterations", getEnvWithDefault("AI_MAX_ITERATIONS", "10"))
	v.SetDefault("ai.tools_enabled", getEnvWithDefault("AI_TOOLS_ENABLED", "true"))
	v.SetDefault("ai.enabled_tools", []string{"http_request", "get_weather", "calculator"})
	v.SetDefault("session.lifetime", getEnvWithDefault("SESSION_LIFETIME", "120"))
	v.SetDefault("session.encrypt", getEnvBoolWithDefault("SESSION_ENCRYPT", false))

	// JWT defaults
	v.SetDefault("jwt.secret", getEnvWithDefault("JWT_SECRET", ""))
	v.SetDefault("jwt.ttl", getEnvWithDefault("JWT_TTL", "60"))
	v.SetDefault("jwt.refresh_ttl", getEnvWithDefault("JWT_REFRESH_TTL", "20160"))

	// Third-party service defaults
	v.SetDefault("services.aws.access_key_id", getEnvWithDefault("AWS_ACCESS_KEY_ID", ""))
	v.SetDefault("services.aws.secret_access_key", getEnvWithDefault("AWS_SECRET_ACCESS_KEY", ""))
	v.SetDefault("services.aws.default_region", getEnvWithDefault("AWS_DEFAULT_REGION", "us-east-1"))
	v.SetDefault("services.aws.bucket", getEnvWithDefault("AWS_BUCKET", ""))

	v.SetDefault("services.pusher.app_id", getEnvWithDefault("PUSHER_APP_ID", ""))
	v.SetDefault("services.pusher.app_key", getEnvWithDefault("PUSHER_APP_KEY", ""))
	v.SetDefault("services.pusher.app_secret", getEnvWithDefault("PUSHER_APP_SECRET", ""))
	v.SetDefault("services.pusher.host", getEnvWithDefault("PUSHER_HOST", ""))
	v.SetDefault("services.pusher.port", getEnvWithDefault("PUSHER_PORT", "443"))
	v.SetDefault("services.pusher.scheme", getEnvWithDefault("PUSHER_SCHEME", "https"))
	v.SetDefault("services.pusher.app_cluster", getEnvWithDefault("PUSHER_APP_CLUSTER", "mt1"))
}

// GetDatabaseConnection returns database connection configuration by name
func (c *Config) GetDatabaseConnection(name string) map[string]interface{} {
	key := "database.connections." + name
	if !c.IsSet(key) {
		return nil
	}
	return c.GetStringMap(key)
}

// Env returns the application environment when called without parameters,
// or gets environment variable value when called with parameters (Goravel compatible)
func (c *Config) Env(args ...string) string {
	if len(args) == 0 {
		// No parameters - return application environment
		return c.GetString("app.env")
	}

	// With parameters - get environment variable (Goravel pattern)
	key := args[0]
	defaultValue := ""
	if len(args) > 1 {
		defaultValue = args[1]
	}
	return c.EnvVar(key, defaultValue)
}

// IsLocal checks if the application is in local environment
func (c *Config) IsLocal() bool {
	return c.Env() == "local"
}

// IsProduction checks if the application is in production environment
func (c *Config) IsProduction() bool {
	return c.Env() == "production"
}

// Debug returns whether debug mode is enabled
func (c *Config) Debug() bool {
	return c.GetBool("app.debug")
}

// loadEnvFile loads environment variables from .env file
func loadEnvFile() {
	// Determine which .env file to load based on APP_ENV
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "local"
	}

	// Try to load environment-specific .env file first
	envFile := ".env." + appEnv
	if _, err := os.Stat(envFile); err == nil {
		if err := godotenv.Load(envFile); err != nil {
			log.Printf("Warning: Could not load %s file: %v", envFile, err)
		}
	}

	// Load default .env file
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: Could not load .env file: %v", err)
		}
	}
}

// EnvVar gets an environment variable with an optional default value
func (c *Config) EnvVar(key string, defaultValue ...string) string {
	value := os.Getenv(key)
	if value == "" && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return value
}

// getEnvWithDefault gets environment variable with default value
func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBoolWithDefault gets environment variable as boolean with default value
func getEnvBoolWithDefault(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return strings.ToLower(value) == "true" || value == "1"
}
