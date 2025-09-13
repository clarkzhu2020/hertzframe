package listeners

import (
	"fmt"

	"hertzframe/framework/events"
)

// DatabaseActivityListener logs database activity
type DatabaseActivityListener struct{}

// NewDatabaseActivityListener creates a new database activity listener
func NewDatabaseActivityListener() *DatabaseActivityListener {
	return &DatabaseActivityListener{}
}

// Handle handles the database event
func (dal *DatabaseActivityListener) Handle(event events.Event) error {
	if dbEvent, ok := event.(*events.DatabaseEvent); ok {
		fmt.Printf("Database %s on table '%s' for record ID: %v\n",
			dbEvent.Operation,
			dbEvent.Table,
			dbEvent.RecordID,
		)

		// Here you could:
		// - Audit log the database changes
		// - Send notifications for critical changes
		// - Update search indexes
		// - Invalidate cache
		// - Replicate to other databases
		// - etc.

		return nil
	}

	return fmt.Errorf("expected DatabaseEvent, got %T", event)
}
