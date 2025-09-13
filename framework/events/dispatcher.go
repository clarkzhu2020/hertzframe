package events

import (
	"reflect"
	"sync"
)

// Event represents an event that can be dispatched
type Event interface {
	GetName() string
}

// Listener represents an event listener
type Listener interface {
	Handle(event Event) error
}

// EventDispatcher manages event dispatching and listener registration
type EventDispatcher struct {
	listeners map[string][]Listener
	mutex     sync.RWMutex
}

// NewEventDispatcher creates a new event dispatcher
func NewEventDispatcher() *EventDispatcher {
	return &EventDispatcher{
		listeners: make(map[string][]Listener),
	}
}

// Listen registers a listener for a specific event
func (ed *EventDispatcher) Listen(eventName string, listener Listener) {
	ed.mutex.Lock()
	defer ed.mutex.Unlock()

	if ed.listeners[eventName] == nil {
		ed.listeners[eventName] = make([]Listener, 0)
	}
	ed.listeners[eventName] = append(ed.listeners[eventName], listener)
}

// ListenFunc registers a function as a listener for a specific event
func (ed *EventDispatcher) ListenFunc(eventName string, handler func(Event) error) {
	listener := &FuncListener{handler: handler}
	ed.Listen(eventName, listener)
}

// Dispatch dispatches an event to all registered listeners
func (ed *EventDispatcher) Dispatch(event Event) error {
	ed.mutex.RLock()
	listeners := ed.listeners[event.GetName()]
	ed.mutex.RUnlock()

	for _, listener := range listeners {
		if err := listener.Handle(event); err != nil {
			return err
		}
	}

	return nil
}

// DispatchAsync dispatches an event asynchronously
func (ed *EventDispatcher) DispatchAsync(event Event) {
	go func() {
		ed.Dispatch(event)
	}()
}

// HasListeners checks if there are listeners for a specific event
func (ed *EventDispatcher) HasListeners(eventName string) bool {
	ed.mutex.RLock()
	defer ed.mutex.RUnlock()

	listeners, exists := ed.listeners[eventName]
	return exists && len(listeners) > 0
}

// GetListeners returns all listeners for a specific event
func (ed *EventDispatcher) GetListeners(eventName string) []Listener {
	ed.mutex.RLock()
	defer ed.mutex.RUnlock()

	if listeners, exists := ed.listeners[eventName]; exists {
		// Return a copy to avoid race conditions
		result := make([]Listener, len(listeners))
		copy(result, listeners)
		return result
	}

	return nil
}

// RemoveListener removes a specific listener from an event
func (ed *EventDispatcher) RemoveListener(eventName string, listener Listener) {
	ed.mutex.Lock()
	defer ed.mutex.Unlock()

	if listeners, exists := ed.listeners[eventName]; exists {
		for i, l := range listeners {
			if reflect.DeepEqual(l, listener) {
				ed.listeners[eventName] = append(listeners[:i], listeners[i+1:]...)
				break
			}
		}
	}
}

// FuncListener wraps a function as a listener
type FuncListener struct {
	handler func(Event) error
}

// Handle implements the Listener interface
func (fl *FuncListener) Handle(event Event) error {
	return fl.handler(event)
}

// BaseEvent provides a base implementation for events
type BaseEvent struct {
	name string
}

// NewBaseEvent creates a new base event
func NewBaseEvent(name string) *BaseEvent {
	return &BaseEvent{name: name}
}

// GetName returns the event name
func (be *BaseEvent) GetName() string {
	return be.name
}
