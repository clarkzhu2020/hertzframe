package session

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	hertzframe_redis "hertzframe/framework/redis"
)

// RedisDriver implements session storage using Redis
type RedisDriver struct {
	client *hertzframe_redis.RedisClient
	prefix string
}

// NewRedisDriver creates a new Redis session driver
func NewRedisDriver(client *hertzframe_redis.RedisClient, prefix string) *RedisDriver {
	if prefix == "" {
		prefix = "sessions"
	}

	return &RedisDriver{
		client: client,
		prefix: prefix,
	}
}

// Read reads session data from Redis
func (d *RedisDriver) Read(sessionID string) (map[string]interface{}, error) {
	ctx := context.Background()

	data, err := d.client.Get(ctx, d.formatKey(sessionID))
	if err == hertzframe_redis.ErrKeyNotFound {
		return make(map[string]interface{}), nil
	}
	if err != nil {
		return nil, err
	}

	var sessionData map[string]interface{}
	if err := json.Unmarshal([]byte(data), &sessionData); err != nil {
		return nil, err
	}

	return sessionData, nil
}

// Write writes session data to Redis
func (d *RedisDriver) Write(sessionID string, data map[string]interface{}) error {
	ctx := context.Background()

	serialized, err := json.Marshal(data)
	if err != nil {
		return err
	}

	// Set with default lifetime of 2 hours
	return d.client.Set(ctx, d.formatKey(sessionID), serialized, 2*time.Hour)
}

// Destroy destroys a session in Redis
func (d *RedisDriver) Destroy(sessionID string) error {
	ctx := context.Background()

	_, err := d.client.Del(ctx, d.formatKey(sessionID))
	return err
}

// GC performs garbage collection (Redis handles TTL automatically)
func (d *RedisDriver) GC(maxLifetime time.Duration) error {
	// Redis automatically expires keys, so we don't need to implement GC
	return nil
}

// formatKey formats a session key with prefix
func (d *RedisDriver) formatKey(sessionID string) string {
	return fmt.Sprintf("%s:%s", d.prefix, sessionID)
}

// FileDriver implements session storage using files
type FileDriver struct {
	path string
}

// NewFileDriver creates a new file session driver
func NewFileDriver(path string) *FileDriver {
	// Ensure directory exists
	os.MkdirAll(path, 0755)

	return &FileDriver{
		path: path,
	}
}

// Read reads session data from a file
func (d *FileDriver) Read(sessionID string) (map[string]interface{}, error) {
	filePath := d.getFilePath(sessionID)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return make(map[string]interface{}), nil
	}

	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var sessionData map[string]interface{}
	if err := json.Unmarshal(content, &sessionData); err != nil {
		return nil, err
	}

	return sessionData, nil
}

// Write writes session data to a file
func (d *FileDriver) Write(sessionID string, data map[string]interface{}) error {
	filePath := d.getFilePath(sessionID)

	serialized, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, serialized, 0644)
}

// Destroy destroys a session file
func (d *FileDriver) Destroy(sessionID string) error {
	filePath := d.getFilePath(sessionID)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil // Already doesn't exist
	}

	return os.Remove(filePath)
}

// GC performs garbage collection on expired session files
func (d *FileDriver) GC(maxLifetime time.Duration) error {
	cutoff := time.Now().Add(-maxLifetime)

	return filepath.Walk(d.path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Continue walking
		}

		// Check if it's a session file
		if !strings.HasPrefix(info.Name(), "sess_") {
			return nil
		}

		// Check if file is expired
		if info.ModTime().Before(cutoff) {
			os.Remove(path)
		}

		return nil
	})
}

// getFilePath returns the file path for a session ID
func (d *FileDriver) getFilePath(sessionID string) string {
	return filepath.Join(d.path, "sess_"+sessionID)
}

// MemoryDriver implements session storage in memory (for testing)
type MemoryDriver struct {
	sessions map[string]*memorySession
}

type memorySession struct {
	data      map[string]interface{}
	createdAt time.Time
	updatedAt time.Time
}

// NewMemoryDriver creates a new memory session driver
func NewMemoryDriver() *MemoryDriver {
	return &MemoryDriver{
		sessions: make(map[string]*memorySession),
	}
}

// Read reads session data from memory
func (d *MemoryDriver) Read(sessionID string) (map[string]interface{}, error) {
	if session, exists := d.sessions[sessionID]; exists {
		return session.data, nil
	}

	return make(map[string]interface{}), nil
}

// Write writes session data to memory
func (d *MemoryDriver) Write(sessionID string, data map[string]interface{}) error {
	now := time.Now()

	if session, exists := d.sessions[sessionID]; exists {
		session.data = data
		session.updatedAt = now
	} else {
		d.sessions[sessionID] = &memorySession{
			data:      data,
			createdAt: now,
			updatedAt: now,
		}
	}

	return nil
}

// Destroy destroys a session in memory
func (d *MemoryDriver) Destroy(sessionID string) error {
	delete(d.sessions, sessionID)
	return nil
}

// GC performs garbage collection on expired sessions in memory
func (d *MemoryDriver) GC(maxLifetime time.Duration) error {
	cutoff := time.Now().Add(-maxLifetime)

	for sessionID, session := range d.sessions {
		if session.updatedAt.Before(cutoff) {
			delete(d.sessions, sessionID)
		}
	}

	return nil
}

// CookieDriver wraps another driver and handles cookies
type CookieDriver struct {
	driver   Driver
	name     string
	path     string
	domain   string
	secure   bool
	httpOnly bool
	maxAge   int
}

// NewCookieDriver creates a new cookie session driver
func NewCookieDriver(driver Driver, name string) *CookieDriver {
	return &CookieDriver{
		driver:   driver,
		name:     name,
		path:     "/",
		httpOnly: true,
		maxAge:   7200, // 2 hours
	}
}

// SetCookieOptions sets cookie options
func (d *CookieDriver) SetCookieOptions(path, domain string, secure, httpOnly bool, maxAge int) {
	d.path = path
	d.domain = domain
	d.secure = secure
	d.httpOnly = httpOnly
	d.maxAge = maxAge
}

// Read reads session data using the underlying driver
func (d *CookieDriver) Read(sessionID string) (map[string]interface{}, error) {
	return d.driver.Read(sessionID)
}

// Write writes session data using the underlying driver
func (d *CookieDriver) Write(sessionID string, data map[string]interface{}) error {
	return d.driver.Write(sessionID, data)
}

// Destroy destroys a session using the underlying driver
func (d *CookieDriver) Destroy(sessionID string) error {
	return d.driver.Destroy(sessionID)
}

// GC performs garbage collection using the underlying driver
func (d *CookieDriver) GC(maxLifetime time.Duration) error {
	return d.driver.GC(maxLifetime)
}

// GetCookieValue returns the cookie value for setting HTTP cookies
func (d *CookieDriver) GetCookieValue() string {
	return d.name + "=" + "session_value" +
		"; Path=" + d.path +
		"; Max-Age=" + strconv.Itoa(d.maxAge)
}
