package listeners

import (
	"fmt"

	"hertzframe/framework/events"
)

// RegisterListeners registers all application event listeners
func RegisterListeners() {
	// User event listeners
	events.Listen(events.UserRegistered, NewUserRegisteredListener())
	events.Listen(events.UserLoggedIn, &UserLoggedInListener{})

	// Request event listeners
	events.Listen(events.RequestStarted, NewRequestLoggerListener())
	events.Listen(events.RequestCompleted, NewRequestLoggerListener())

	// Database event listeners
	events.Listen(events.RecordCreated, NewDatabaseActivityListener())
	events.Listen(events.RecordUpdated, NewDatabaseActivityListener())
	events.Listen(events.RecordDeleted, NewDatabaseActivityListener())

	// System event listeners
	events.ListenFunc(events.ApplicationStarted, func(event events.Event) error {
		if sysEvent, ok := event.(*events.SystemEvent); ok {
			fmt.Printf("🚀 Application started: %s\n", sysEvent.Message)
		}
		return nil
	})

	events.ListenFunc(events.ApplicationStopped, func(event events.Event) error {
		if sysEvent, ok := event.(*events.SystemEvent); ok {
			fmt.Printf("🛑 Application stopped: %s\n", sysEvent.Message)
		}
		return nil
	})

	events.ListenFunc(events.ErrorOccurred, func(event events.Event) error {
		if sysEvent, ok := event.(*events.SystemEvent); ok {
			fmt.Printf("❌ Error occurred: %s\n", sysEvent.Message)
		}
		return nil
	})
}

// UserLoggedInListener handles user login events
type UserLoggedInListener struct{}

// Handle handles the user logged in event
func (ull *UserLoggedInListener) Handle(event events.Event) error {
	if userEvent, ok := event.(*events.UserEvent); ok {
		fmt.Printf("User logged in: %s from IP: %v\n", userEvent.Username, userEvent.Data["ip"])

		// Here you could:
		// - Update last login timestamp
		// - Log security event
		// - Send login notification email
		// - Check for suspicious activity
		// - etc.

		return nil
	}

	return fmt.Errorf("expected UserEvent, got %T", event)
}
