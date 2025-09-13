package providers

import (
	"hertzframe/framework/events"
)

// EventServiceProvider is the event service provider
type EventServiceProvider struct{}

// NewEventServiceProvider creates a new event service provider
func NewEventServiceProvider() *EventServiceProvider {
	return &EventServiceProvider{}
}

// Register registers the event service provider
func (esp *EventServiceProvider) Register() error {
	// Initialize the event system
	events.Initialize()
	return nil
}

// Boot boots the event service provider
func (esp *EventServiceProvider) Boot() error {
	// Register default event listeners
	esp.registerDefaultListeners()
	return nil
}

// registerDefaultListeners registers default event listeners
func (esp *EventServiceProvider) registerDefaultListeners() {
	// Register system event listeners
	events.ListenFunc(events.ApplicationStarted, func(event events.Event) error {
		if sysEvent, ok := event.(*events.SystemEvent); ok {
			// Log application started event
			// logging.Log("info", sysEvent.Message)
			_ = sysEvent
		}
		return nil
	})

	events.ListenFunc(events.ApplicationStopped, func(event events.Event) error {
		if sysEvent, ok := event.(*events.SystemEvent); ok {
			// Log application stopped event
			// logging.Log("info", sysEvent.Message)
			_ = sysEvent
		}
		return nil
	})

	events.ListenFunc(events.ErrorOccurred, func(event events.Event) error {
		if sysEvent, ok := event.(*events.SystemEvent); ok {
			// Log error event
			// logging.Log("error", sysEvent.Message)
			_ = sysEvent
		}
		return nil
	})

	// Register user event listeners
	events.ListenFunc(events.UserRegistered, func(event events.Event) error {
		if userEvent, ok := event.(*events.UserEvent); ok {
			// Handle user registration (send welcome email, etc.)
			// emailService.SendWelcomeEmail(userEvent.Email)
			_ = userEvent
		}
		return nil
	})

	events.ListenFunc(events.UserLoggedIn, func(event events.Event) error {
		if userEvent, ok := event.(*events.UserEvent); ok {
			// Handle user login (log activity, update last login, etc.)
			// userService.UpdateLastLogin(userEvent.UserID)
			_ = userEvent
		}
		return nil
	})

	// Register request event listeners
	events.ListenFunc(events.RequestStarted, func(event events.Event) error {
		if reqEvent, ok := event.(*events.RequestEvent); ok {
			// Log request started
			// logger.LogRequest(reqEvent)
			_ = reqEvent
		}
		return nil
	})

	events.ListenFunc(events.RequestCompleted, func(event events.Event) error {
		if reqEvent, ok := event.(*events.RequestEvent); ok {
			// Log request completed
			// logger.LogRequestCompletion(reqEvent)
			_ = reqEvent
		}
		return nil
	})
}
