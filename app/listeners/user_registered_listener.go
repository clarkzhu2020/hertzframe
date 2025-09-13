package listeners

import (
	"fmt"

	"hertzframe/framework/events"
)

// UserRegisteredListener handles user registration events
type UserRegisteredListener struct{}

// NewUserRegisteredListener creates a new user registered listener
func NewUserRegisteredListener() *UserRegisteredListener {
	return &UserRegisteredListener{}
}

// Handle handles the user registered event
func (url *UserRegisteredListener) Handle(event events.Event) error {
	if userEvent, ok := event.(*events.UserEvent); ok {
		fmt.Printf("User registered: %s (%s)\n", userEvent.Username, userEvent.Email)

		// Here you could:
		// - Send welcome email
		// - Create user profile
		// - Log the registration
		// - Send notification to admins
		// - etc.

		return nil
	}

	return fmt.Errorf("expected UserEvent, got %T", event)
}
