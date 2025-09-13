package events

import (
	"time"

	"github.com/cloudwego/hertz/pkg/app"
)

// UserEvent represents user-related events
type UserEvent struct {
	*BaseEvent
	UserID   uint
	Username string
	Email    string
	Data     map[string]interface{}
}

// NewUserEvent creates a new user event
func NewUserEvent(eventName string, userID uint, username, email string) *UserEvent {
	return &UserEvent{
		BaseEvent: NewBaseEvent(eventName),
		UserID:    userID,
		Username:  username,
		Email:     email,
		Data:      make(map[string]interface{}),
	}
}

// RequestEvent represents HTTP request events
type RequestEvent struct {
	*BaseEvent
	Context   *app.RequestContext
	Method    string
	Path      string
	IP        string
	UserAgent string
	Timestamp time.Time
	Data      map[string]interface{}
}

// NewRequestEvent creates a new request event
func NewRequestEvent(eventName string, ctx *app.RequestContext) *RequestEvent {
	return &RequestEvent{
		BaseEvent: NewBaseEvent(eventName),
		Context:   ctx,
		Method:    string(ctx.Method()),
		Path:      string(ctx.Path()),
		IP:        ctx.ClientIP(),
		UserAgent: string(ctx.UserAgent()),
		Timestamp: time.Now(),
		Data:      make(map[string]interface{}),
	}
}

// DatabaseEvent represents database-related events
type DatabaseEvent struct {
	*BaseEvent
	Table     string
	Operation string
	RecordID  interface{}
	OldData   map[string]interface{}
	NewData   map[string]interface{}
	Timestamp time.Time
}

// NewDatabaseEvent creates a new database event
func NewDatabaseEvent(eventName, table, operation string, recordID interface{}) *DatabaseEvent {
	return &DatabaseEvent{
		BaseEvent: NewBaseEvent(eventName),
		Table:     table,
		Operation: operation,
		RecordID:  recordID,
		OldData:   make(map[string]interface{}),
		NewData:   make(map[string]interface{}),
		Timestamp: time.Now(),
	}
}

// SystemEvent represents system-level events
type SystemEvent struct {
	*BaseEvent
	Level     string
	Message   string
	Context   map[string]interface{}
	Timestamp time.Time
}

// NewSystemEvent creates a new system event
func NewSystemEvent(eventName, level, message string) *SystemEvent {
	return &SystemEvent{
		BaseEvent: NewBaseEvent(eventName),
		Level:     level,
		Message:   message,
		Context:   make(map[string]interface{}),
		Timestamp: time.Now(),
	}
}

// Common event name constants
const (
	// User events
	UserRegistered = "user.registered"
	UserLoggedIn   = "user.logged_in"
	UserLoggedOut  = "user.logged_out"
	UserUpdated    = "user.updated"
	UserDeleted    = "user.deleted"

	// Request events
	RequestStarted   = "request.started"
	RequestCompleted = "request.completed"
	RequestFailed    = "request.failed"

	// Database events
	RecordCreated = "record.created"
	RecordUpdated = "record.updated"
	RecordDeleted = "record.deleted"

	// System events
	ApplicationStarted = "application.started"
	ApplicationStopped = "application.stopped"
	ErrorOccurred      = "error.occurred"
)
