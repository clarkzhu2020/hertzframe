package logging

import (
	"sync"
)

var (
	// Global log manager instance
	manager *LogManager
	// Mutex for thread safety
	mutex sync.RWMutex
	// Flag to check if logging is initialized
	initialized bool
)

// Initialize initializes the global log manager
func Initialize() {
	mutex.Lock()
	defer mutex.Unlock()

	if !initialized {
		manager = NewLogManager()

		// Register default channels
		manager.RegisterChannel("app", NewFileHandler("storage/logs/app.log"))
		manager.RegisterChannel("error", NewFileHandler("storage/logs/error.log"))
		manager.RegisterChannel("debug", NewFileHandler("storage/logs/debug.log"))
		manager.RegisterChannel("console", NewConsoleHandler())

		initialized = true
	}
}

// GetManager returns the global log manager
func GetManager() *LogManager {
	if !initialized {
		Initialize()
	}

	mutex.RLock()
	defer mutex.RUnlock()
	return manager
}

// Channel gets a logger for a specific channel
func Channel(name string) *Logger {
	return GetManager().Channel(name)
}

// App returns the app logger
func App() *Logger {
	return Channel("app")
}

// Error returns the error logger
func Error() *Logger {
	return Channel("error")
}

// Debug returns the debug logger
func Debug() *Logger {
	return Channel("debug")
}

// Console returns the console logger
func Console() *Logger {
	return Channel("console")
}

// Info logs an info message to the app channel
func Info(message string, context ...map[string]interface{}) {
	App().Info(message, context...)
}

// Warning logs a warning message to the app channel
func Warning(message string, context ...map[string]interface{}) {
	App().Warning(message, context...)
}

// ErrorLog logs an error message to the error channel
func ErrorLog(message string, context ...map[string]interface{}) {
	Error().Error(message, context...)
}

// DebugLog logs a debug message to the debug channel
func DebugLog(message string, context ...map[string]interface{}) {
	Debug().Debug(message, context...)
}
