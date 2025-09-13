package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnvVariables(t *testing.T) {
	// Test Env method with default value
	config := Load()

	// Test existing environment variable
	os.Setenv("TEST_VAR", "test_value")
	defer os.Unsetenv("TEST_VAR")

	result := config.EnvVar("TEST_VAR", "default")
	assert.Equal(t, "test_value", result)

	// Test non-existing environment variable with default
	result = config.EnvVar("NON_EXISTING_VAR", "default_value")
	assert.Equal(t, "default_value", result)

	// Test non-existing environment variable without default
	result = config.EnvVar("NON_EXISTING_VAR")
	assert.Equal(t, "", result)
}

func TestEnvironmentBasedConfig(t *testing.T) {
	// Set environment variables
	os.Setenv("APP_NAME", "TestApp")
	os.Setenv("APP_DEBUG", "false")
	os.Setenv("DB_HOST", "test.example.com")

	defer func() {
		os.Unsetenv("APP_NAME")
		os.Unsetenv("APP_DEBUG")
		os.Unsetenv("DB_HOST")
	}()

	config := Load()

	// Test that environment variables override defaults
	assert.Equal(t, "TestApp", config.GetString("app.name"))
	assert.Equal(t, false, config.GetBool("app.debug"))
	assert.Equal(t, "test.example.com", config.GetString("database.connections.mysql.host"))
}
