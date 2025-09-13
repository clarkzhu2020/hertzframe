package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// LogLevel represents different log levels
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARNING
	ERROR
	CRITICAL
)

// String returns string representation of log level
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARNING:
		return "WARNING"
	case ERROR:
		return "ERROR"
	case CRITICAL:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}

// Logger represents a logger instance
type Logger struct {
	name    string
	level   LogLevel
	handler LogHandler
	mutex   sync.RWMutex
}

// LogHandler defines interface for log handlers
type LogHandler interface {
	Handle(level LogLevel, message string, context map[string]interface{})
}

// LogManager manages multiple loggers and channels
type LogManager struct {
	loggers  map[string]*Logger
	channels map[string]LogHandler
	mutex    sync.RWMutex
}

// NewLogManager creates a new log manager
func NewLogManager() *LogManager {
	return &LogManager{
		loggers:  make(map[string]*Logger),
		channels: make(map[string]LogHandler),
	}
}

// Channel gets or creates a logger for a specific channel
func (lm *LogManager) Channel(name string) *Logger {
	lm.mutex.RLock()
	logger, exists := lm.loggers[name]
	lm.mutex.RUnlock()

	if exists {
		return logger
	}

	lm.mutex.Lock()
	defer lm.mutex.Unlock()

	// Double check after acquiring write lock
	if logger, exists := lm.loggers[name]; exists {
		return logger
	}

	// Create new logger
	handler := lm.getHandler(name)
	logger = &Logger{
		name:    name,
		level:   INFO,
		handler: handler,
	}

	lm.loggers[name] = logger
	return logger
}

// getHandler gets the appropriate handler for a channel
func (lm *LogManager) getHandler(channel string) LogHandler {
	if handler, exists := lm.channels[channel]; exists {
		return handler
	}

	// Default to file handler
	return NewFileHandler(fmt.Sprintf("storage/logs/%s.log", channel))
}

// RegisterChannel registers a custom handler for a channel
func (lm *LogManager) RegisterChannel(name string, handler LogHandler) {
	lm.mutex.Lock()
	defer lm.mutex.Unlock()
	lm.channels[name] = handler
}

// FileHandler writes logs to files
type FileHandler struct {
	filename string
	file     *os.File
	mutex    sync.Mutex
}

// NewFileHandler creates a new file handler
func NewFileHandler(filename string) *FileHandler {
	// Ensure directory exists
	dir := filepath.Dir(filename)
	os.MkdirAll(dir, 0755)

	return &FileHandler{
		filename: filename,
	}
}

// Handle writes log message to file
func (fh *FileHandler) Handle(level LogLevel, message string, context map[string]interface{}) {
	fh.mutex.Lock()
	defer fh.mutex.Unlock()

	// Open file if not already open
	if fh.file == nil {
		file, err := os.OpenFile(fh.filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			log.Printf("Failed to open log file %s: %v", fh.filename, err)
			return
		}
		fh.file = file
	}

	// Format log message
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logLine := fmt.Sprintf("[%s] %s: %s", timestamp, level.String(), message)

	// Add context if provided
	if len(context) > 0 {
		contextStr := formatContext(context)
		logLine += " " + contextStr
	}

	logLine += "\n"

	// Write to file
	fh.file.WriteString(logLine)
	fh.file.Sync()
}

// ConsoleHandler writes logs to console
type ConsoleHandler struct {
	writer io.Writer
}

// NewConsoleHandler creates a new console handler
func NewConsoleHandler() *ConsoleHandler {
	return &ConsoleHandler{
		writer: os.Stdout,
	}
}

// Handle writes log message to console
func (ch *ConsoleHandler) Handle(level LogLevel, message string, context map[string]interface{}) {
	timestamp := time.Now().Format("15:04:05")
	logLine := fmt.Sprintf("[%s] %s: %s", timestamp, level.String(), message)

	// Add context if provided
	if len(context) > 0 {
		contextStr := formatContext(context)
		logLine += " " + contextStr
	}

	fmt.Fprintln(ch.writer, logLine)
}

// formatContext formats context map for logging
func formatContext(context map[string]interface{}) string {
	var parts []string
	for key, value := range context {
		parts = append(parts, fmt.Sprintf("%s=%v", key, value))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// Debug logs a debug message
func (l *Logger) Debug(message string, context ...map[string]interface{}) {
	l.log(DEBUG, message, context...)
}

// Info logs an info message
func (l *Logger) Info(message string, context ...map[string]interface{}) {
	l.log(INFO, message, context...)
}

// Warning logs a warning message
func (l *Logger) Warning(message string, context ...map[string]interface{}) {
	l.log(WARNING, message, context...)
}

// Error logs an error message
func (l *Logger) Error(message string, context ...map[string]interface{}) {
	l.log(ERROR, message, context...)
}

// Critical logs a critical message
func (l *Logger) Critical(message string, context ...map[string]interface{}) {
	l.log(CRITICAL, message, context...)
}

// log writes a log message
func (l *Logger) log(level LogLevel, message string, context ...map[string]interface{}) {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	// Check if we should log this level
	if level < l.level {
		return
	}

	// Merge context
	ctx := make(map[string]interface{})
	for _, c := range context {
		for k, v := range c {
			ctx[k] = v
		}
	}

	// Add channel name to context
	ctx["channel"] = l.name

	// Handle the log
	l.handler.Handle(level, message, ctx)
}

// SetLevel sets the minimum log level
func (l *Logger) SetLevel(level LogLevel) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.level = level
}
