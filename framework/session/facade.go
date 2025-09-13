package session

import (
	"sync"
	"time"
)

var (
	instance *Store
	once     sync.Once
	mutex    sync.RWMutex
)

// Initialize initializes the global session store
func Initialize(driver Driver, name string, lifetime time.Duration) {
	once.Do(func() {
		instance = NewStore(driver, name, lifetime)
	})
}

// GetInstance returns the global session store instance
func GetInstance() *Store {
	mutex.RLock()
	defer mutex.RUnlock()

	if instance == nil {
		panic("Session store not initialized. Call session.Initialize() first.")
	}
	return instance
}

// Start starts a new session or loads an existing one using the global store
func Start(sessionID string) (Session, error) {
	return GetInstance().Start(sessionID)
}

// Destroy destroys a session using the global store
func Destroy(sessionID string) error {
	return GetInstance().Destroy(sessionID)
}

// GC performs garbage collection using the global store
func GC() error {
	return GetInstance().GC()
}

// Manager provides additional session management functionality
type Manager struct {
	store *Store
	mutex sync.RWMutex
}

// NewManager creates a new session manager
func NewManager(store *Store) *Manager {
	return &Manager{
		store: store,
	}
}

// GetManager returns a session manager using the global store
func GetManager() *Manager {
	return NewManager(GetInstance())
}

// CreateSession creates a new session with the given data
func (m *Manager) CreateSession(data map[string]interface{}) (Session, error) {
	session, err := m.store.Start("")
	if err != nil {
		return nil, err
	}

	for key, value := range data {
		session.Put(key, value)
	}

	return session, session.Save()
}

// GetSession retrieves an existing session by ID
func (m *Manager) GetSession(sessionID string) (Session, error) {
	return m.store.Start(sessionID)
}

// RegenerateID regenerates the session ID for security
func (m *Manager) RegenerateID(session Session) error {
	return session.Regenerate()
}

// IsValidSessionID checks if a session ID is valid format
func (m *Manager) IsValidSessionID(sessionID string) bool {
	// Basic validation - session ID should be non-empty and reasonable length
	return sessionID != "" && len(sessionID) >= 10 && len(sessionID) <= 128
}

// CleanExpired cleans up expired sessions
func (m *Manager) CleanExpired() error {
	return m.store.GC()
}

// GetSessionCount returns the number of active sessions (for memory driver)
func (m *Manager) GetSessionCount() int {
	// This would need driver-specific implementation
	// For now, return -1 to indicate not supported
	return -1
}

// Flash convenience methods for the global session
var currentSession Session

// SetCurrentSession sets the current session for flash methods
func SetCurrentSession(session Session) {
	currentSession = session
}

// Flash stores a flash message in the current session
func Flash(key string, value interface{}) {
	if currentSession != nil {
		currentSession.Flash(key, value)
	}
}

// FlashNow stores a flash message for the current request
func FlashNow(key string, value interface{}) {
	if currentSession != nil {
		currentSession.FlashNow(key, value)
	}
}

// GetFlash retrieves flash messages from the current session
func GetFlash() map[string]interface{} {
	if currentSession != nil {
		return currentSession.GetFlashBag()
	}
	return make(map[string]interface{})
}

// Put stores a value in the current session
func Put(key string, value interface{}) {
	if currentSession != nil {
		currentSession.Put(key, value)
	}
}

// Get retrieves a value from the current session
func Get(key string) interface{} {
	if currentSession != nil {
		return currentSession.Get(key)
	}
	return nil
}

// Has checks if a key exists in the current session
func Has(key string) bool {
	if currentSession != nil {
		return currentSession.Has(key)
	}
	return false
}

// Forget removes a key from the current session
func Forget(key string) {
	if currentSession != nil {
		currentSession.Forget(key)
	}
}

// Save saves the current session
func Save() error {
	if currentSession != nil {
		return currentSession.Save()
	}
	return ErrSessionNotStarted
}
