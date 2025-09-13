package session

import (
	"fmt"
	"sync"
	"time"
)

// Session represents a user session
type Session interface {
	ID() string
	Get(key string) interface{}
	Put(key string, value interface{})
	Has(key string) bool
	Forget(key string)
	Flush()
	Flash(key string, value interface{})
	FlashNow(key string, value interface{})
	GetFlashBag() map[string]interface{}
	All() map[string]interface{}
	Save() error
	Regenerate() error
	Invalidate() error
	IsStarted() bool
	SetMaxInactiveInterval(interval time.Duration)
	GetMaxInactiveInterval() time.Duration
}

// Driver interface for session drivers
type Driver interface {
	Read(sessionID string) (map[string]interface{}, error)
	Write(sessionID string, data map[string]interface{}) error
	Destroy(sessionID string) error
	GC(maxLifetime time.Duration) error
}

// Store manages sessions using a driver
type Store struct {
	driver   Driver
	name     string
	lifetime time.Duration
	mutex    sync.RWMutex
}

// NewStore creates a new session store
func NewStore(driver Driver, name string, lifetime time.Duration) *Store {
	return &Store{
		driver:   driver,
		name:     name,
		lifetime: lifetime,
	}
}

// sessionImpl implements the Session interface
type sessionImpl struct {
	id          string
	data        map[string]interface{}
	flashData   map[string]interface{}
	store       *Store
	started     bool
	maxLifetime time.Duration
	mutex       sync.RWMutex
}

// Start starts a new session or loads an existing one
func (s *Store) Start(sessionID string) (Session, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if sessionID == "" {
		sessionID = generateSessionID()
	}

	// Try to load existing session data
	data, err := s.driver.Read(sessionID)
	if err != nil {
		// Create new session if not found
		data = make(map[string]interface{})
	}

	session := &sessionImpl{
		id:          sessionID,
		data:        data,
		flashData:   make(map[string]interface{}),
		store:       s,
		started:     true,
		maxLifetime: s.lifetime,
	}

	return session, nil
}

// Destroy destroys a session
func (s *Store) Destroy(sessionID string) error {
	return s.driver.Destroy(sessionID)
}

// GC performs garbage collection on expired sessions
func (s *Store) GC() error {
	return s.driver.GC(s.lifetime)
}

// Session implementation methods

// ID returns the session ID
func (s *sessionImpl) ID() string {
	return s.id
}

// Get retrieves a value from the session
func (s *sessionImpl) Get(key string) interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.data[key]
}

// Put stores a value in the session
func (s *sessionImpl) Put(key string, value interface{}) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.data[key] = value
}

// Has checks if a key exists in the session
func (s *sessionImpl) Has(key string) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	_, exists := s.data[key]
	return exists
}

// Forget removes a key from the session
func (s *sessionImpl) Forget(key string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.data, key)
}

// Flush removes all data from the session
func (s *sessionImpl) Flush() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.data = make(map[string]interface{})
	s.flashData = make(map[string]interface{})
}

// Flash stores a value for the next request only
func (s *sessionImpl) Flash(key string, value interface{}) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.flashData == nil {
		s.flashData = make(map[string]interface{})
	}
	s.flashData[key] = value
}

// FlashNow stores a value for the current request only
func (s *sessionImpl) FlashNow(key string, value interface{}) {
	s.Put("_flash."+key, value)
}

// GetFlashBag returns all flash data
func (s *sessionImpl) GetFlashBag() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	flash := make(map[string]interface{})

	// Get flash data from current request
	for key, value := range s.data {
		if len(key) > 7 && key[:7] == "_flash." {
			flashKey := key[7:]
			flash[flashKey] = value
		}
	}

	return flash
}

// All returns all session data
func (s *sessionImpl) All() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Create a copy to avoid concurrent modification
	result := make(map[string]interface{})
	for k, v := range s.data {
		result[k] = v
	}

	return result
}

// Save persists the session data
func (s *sessionImpl) Save() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Move flash data to session data for next request
	for key, value := range s.flashData {
		s.data["_flash."+key] = value
	}
	s.flashData = make(map[string]interface{})

	// Clean up old flash data
	for key := range s.data {
		if len(key) > 7 && key[:7] == "_flash." {
			delete(s.data, key)
		}
	}

	// Add flash data for next request
	for key, value := range s.flashData {
		s.data["_flash."+key] = value
	}

	return s.store.driver.Write(s.id, s.data)
}

// Regenerate generates a new session ID
func (s *sessionImpl) Regenerate() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Destroy old session
	oldID := s.id
	s.store.driver.Destroy(oldID)

	// Generate new ID
	s.id = generateSessionID()

	// Save with new ID
	return s.store.driver.Write(s.id, s.data)
}

// Invalidate destroys the session
func (s *sessionImpl) Invalidate() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.data = make(map[string]interface{})
	s.flashData = make(map[string]interface{})
	s.started = false

	return s.store.driver.Destroy(s.id)
}

// IsStarted returns whether the session is started
func (s *sessionImpl) IsStarted() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.started
}

// SetMaxInactiveInterval sets the maximum inactive interval
func (s *sessionImpl) SetMaxInactiveInterval(interval time.Duration) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.maxLifetime = interval
}

// GetMaxInactiveInterval returns the maximum inactive interval
func (s *sessionImpl) GetMaxInactiveInterval() time.Duration {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.maxLifetime
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
	return fmt.Sprintf("sess_%d", time.Now().UnixNano())
}
