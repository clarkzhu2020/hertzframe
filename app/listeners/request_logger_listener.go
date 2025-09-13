package listeners

import (
	"fmt"
	"time"

	"hertzframe/framework/events"
)

// RequestLoggerListener logs HTTP requests
type RequestLoggerListener struct{}

// NewRequestLoggerListener creates a new request logger listener
func NewRequestLoggerListener() *RequestLoggerListener {
	return &RequestLoggerListener{}
}

// Handle handles the request event
func (rll *RequestLoggerListener) Handle(event events.Event) error {
	if reqEvent, ok := event.(*events.RequestEvent); ok {
		timestamp := reqEvent.Timestamp.Format(time.RFC3339)
		fmt.Printf("[%s] %s %s - %s (%s)\n",
			timestamp,
			reqEvent.Method,
			reqEvent.Path,
			reqEvent.IP,
			reqEvent.UserAgent,
		)

		// Here you could:
		// - Write to log file
		// - Send to external logging service
		// - Store in database
		// - Send metrics to monitoring system
		// - etc.

		return nil
	}

	return fmt.Errorf("expected RequestEvent, got %T", event)
}
