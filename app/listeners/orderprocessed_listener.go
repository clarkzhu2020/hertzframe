package listeners

import (
	"fmt"

	"hertzframe/framework/events"
)

// OrderProcessedListener handles OrderProcessed events
type OrderProcessedListener struct{}

// NewOrderProcessedListener creates a new OrderProcessed listener
func NewOrderProcessedListener() *OrderProcessedListener {
	return &OrderProcessedListener{}
}

// Handle handles the event
func (l *OrderProcessedListener) Handle(event events.Event) error {
	// Add your event handling logic here
	// Example:
	// if customEvent, ok := event.(*events.CustomEvent); ok {
	//     fmt.Printf("Handling custom event: %s\n", customEvent.GetName())
	//     return nil
	// }
	
	fmt.Printf("Handling event: %s\n", event.GetName())
	return nil
}
