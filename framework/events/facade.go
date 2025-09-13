package events

import (
	"sync"

	"hertzframe/framework/config"
)

var (
	// Global event dispatcher instance
	dispatcher *EventDispatcher
	// Mutex for thread safety
	dispatcherMutex sync.RWMutex
	// Flag to check if dispatcher is initialized
	dispatcherInitialized bool
)

// Initialize initializes the global event dispatcher
func Initialize() {
	dispatcherMutex.Lock()
	defer dispatcherMutex.Unlock()

	if !dispatcherInitialized {
		// Initialize config if not already done
		if !config.IsSet("events") {
			config.Initialize()
		}

		dispatcher = NewEventDispatcher()
		dispatcherInitialized = true
	}
}

// GetDispatcher returns the global event dispatcher
func GetDispatcher() *EventDispatcher {
	dispatcherMutex.RLock()
	defer dispatcherMutex.RUnlock()

	if !dispatcherInitialized {
		Initialize()
	}

	return dispatcher
}

// Listen registers a listener for a specific event (facade)
func Listen(eventName string, listener Listener) {
	GetDispatcher().Listen(eventName, listener)
}

// ListenFunc registers a function as a listener for a specific event (facade)
func ListenFunc(eventName string, handler func(Event) error) {
	GetDispatcher().ListenFunc(eventName, handler)
}

// Dispatch dispatches an event to all registered listeners (facade)
func Dispatch(event Event) error {
	return GetDispatcher().Dispatch(event)
}

// DispatchAsync dispatches an event asynchronously (facade)
func DispatchAsync(event Event) {
	GetDispatcher().DispatchAsync(event)
}

// HasListeners checks if there are listeners for a specific event (facade)
func HasListeners(eventName string) bool {
	return GetDispatcher().HasListeners(eventName)
}

// GetListeners returns all listeners for a specific event (facade)
func GetListeners(eventName string) []Listener {
	return GetDispatcher().GetListeners(eventName)
}

// RemoveListener removes a specific listener from an event (facade)
func RemoveListener(eventName string, listener Listener) {
	GetDispatcher().RemoveListener(eventName, listener)
}
