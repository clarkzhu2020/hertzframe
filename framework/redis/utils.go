package redis

import (
	"strconv"
	"time"
)

// parseDuration converts various types to time.Duration
func parseDuration(expiration interface{}) (time.Duration, error) {
	switch exp := expiration.(type) {
	case time.Duration:
		return exp, nil
	case int:
		return time.Duration(exp) * time.Second, nil
	case int64:
		return time.Duration(exp) * time.Second, nil
	case float64:
		return time.Duration(exp) * time.Second, nil
	case string:
		// Try to parse as seconds first
		if seconds, err := strconv.ParseInt(exp, 10, 64); err == nil {
			return time.Duration(seconds) * time.Second, nil
		}
		// Try to parse as duration string
		return time.ParseDuration(exp)
	case nil:
		return 0, nil
	default:
		return 0, ErrInvalidConfiguration
	}
}

// formatKey adds a prefix to a key if needed
func formatKey(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + ":" + key
}

// validateConfig validates Redis configuration
func validateConfig(config *Config) error {
	if config.Host == "" {
		return ErrInvalidConfiguration
	}
	if config.Port == "" {
		config.Port = "6379"
	}
	if config.Database < 0 {
		config.Database = 0
	}
	return nil
}
