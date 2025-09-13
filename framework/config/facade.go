package config

import (
	"sync"
)

var (
	// Global config instance
	instance *Config
	// Mutex for thread safety
	mutex sync.RWMutex
	// Flag to check if config is initialized
	initialized bool
)

// Initialize initializes the global config instance
func Initialize() {
	mutex.Lock()
	defer mutex.Unlock()

	if !initialized {
		instance = Load()
		initialized = true
	}
}

// GetInstance returns the global config instance
func GetInstance() *Config {
	if !initialized {
		mutex.Lock()
		if !initialized {
			instance = Load()
			initialized = true
		}
		mutex.Unlock()
	}

	mutex.RLock()
	defer mutex.RUnlock()
	return instance
}

// GetString returns a string value from config
func GetString(key string) string {
	return GetInstance().GetString(key)
}

// GetInt returns an int value from config
func GetInt(key string) int {
	return GetInstance().GetInt(key)
}

// GetBool returns a bool value from config
func GetBool(key string) bool {
	return GetInstance().GetBool(key)
}

// GetStringMapString returns a map[string]string from config
func GetStringMapString(key string) map[string]string {
	return GetInstance().GetStringMapString(key)
}

// GetStringSlice returns a string slice from config
func GetStringSlice(key string) []string {
	return GetInstance().GetStringSlice(key)
}

// IsSet checks if a key is set in config
func IsSet(key string) bool {
	return GetInstance().IsSet(key)
}

// Get returns an interface{} value from config
func Get(key string) interface{} {
	return GetInstance().Get(key)
}

// Set sets a value in config
func Set(key string, value interface{}) {
	GetInstance().Set(key, value)
}

// Env returns the application environment when called without parameters,
// or gets environment variable value when called with parameters (Goravel compatible)
func Env(args ...string) string {
	return GetInstance().Env(args...)
}

// IsLocal checks if the application is in local environment
func IsLocal() bool {
	return GetInstance().IsLocal()
}

// IsProduction checks if the application is in production environment
func IsProduction() bool {
	return GetInstance().IsProduction()
}

// Debug returns whether debug mode is enabled
func Debug() bool {
	return GetInstance().Debug()
}

// EnvVar gets an environment variable with an optional default value
func EnvVar(key string, defaultValue ...string) string {
	return GetInstance().EnvVar(key, defaultValue...)
}
