package events

import (
	"hertzframe/framework/events"
)

// OrderEvent represents a Order event
type OrderEvent struct {
	*events.BaseEvent
	// Add your event data fields here
	// Example:
	// UserID uint
	// Data   map[string]interface{}
}

// NewOrderEvent creates a new Order event
func NewOrderEvent(eventName string) *OrderEvent {
	return &OrderEvent{
		BaseEvent: events.NewBaseEvent(eventName),
		// Initialize your fields here
	}
}
