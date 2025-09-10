package config

// GetString returns a string value from config
func (c *Config) GetString(key string) string {
	return c.Viper.GetString(key)
}

// GetInt returns an int value from config
func (c *Config) GetInt(key string) int {
	return c.Viper.GetInt(key)
}

// GetBool returns a bool value from config
func (c *Config) GetBool(key string) bool {
	return c.Viper.GetBool(key)
}

// GetStringMapString returns a map[string]string from config
func (c *Config) GetStringMapString(key string) map[string]string {
	return c.Viper.GetStringMapString(key)
}

// GetStringSlice returns a string slice from config
func (c *Config) GetStringSlice(key string) []string {
	return c.Viper.GetStringSlice(key)
}

// IsSet checks if a key is set in config
func (c *Config) IsSet(key string) bool {
	return c.Viper.IsSet(key)
}

// Get returns an interface{} value from config
func (c *Config) Get(key string) interface{} {
	return c.Viper.Get(key)
}

// Set sets a value in config
func (c *Config) Set(key string, value interface{}) {
	c.Viper.Set(key, value)
}

// AllSettings returns all settings as a map
func (c *Config) AllSettings() map[string]interface{} {
	return c.Viper.AllSettings()
}

// Env returns the application environment
func (c *Config) Env() string {
	return c.GetString("app.env")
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

// AppConfig returns the application configuration
func (c *Config) AppConfig() map[string]interface{} {
	return c.GetStringMap("app")
}

// DatabaseConfig returns the database configuration
func (c *Config) DatabaseConfig() map[string]interface{} {
	return c.GetStringMap("database")
}

// GetDatabaseConnection returns a specific database connection configuration
func (c *Config) GetDatabaseConnection(name string) map[string]interface{} {
	return c.GetStringMap("database.connections." + name)
}

// GetStringMap returns a map[string]interface{} from config
func (c *Config) GetStringMap(key string) map[string]interface{} {
	return c.Viper.GetStringMap(key)
}
