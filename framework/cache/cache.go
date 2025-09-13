package cache

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

// Cache interface defines methods for cache operations
type Cache interface {
	Get(ctx context.Context, key string, dest interface{}) error
	Put(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Has(ctx context.Context, key string) (bool, error)
	Forget(ctx context.Context, key string) error
	Flush(ctx context.Context) error
	Forever(ctx context.Context, key string, value interface{}) error
	Remember(ctx context.Context, key string, expiration time.Duration, callback func() (interface{}, error)) (interface{}, error)
	Increment(ctx context.Context, key string, value int64) (int64, error)
	Decrement(ctx context.Context, key string, value int64) (int64, error)
	GetMany(ctx context.Context, keys []string) (map[string]interface{}, error)
	PutMany(ctx context.Context, values map[string]interface{}, expiration time.Duration) error
	Tags(tags ...string) TaggedCache
	Prefix(prefix string) Cache
}

// TaggedCache interface for tagged cache operations
type TaggedCache interface {
	Cache
	FlushTags(ctx context.Context, tags ...string) error
}

// CacheDriver interface for cache drivers
type CacheDriver interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Put(ctx context.Context, key string, value []byte, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
	Flush(ctx context.Context) error
	GetMany(ctx context.Context, keys []string) (map[string][]byte, error)
	PutMany(ctx context.Context, values map[string][]byte, expiration time.Duration) error
	Increment(ctx context.Context, key string, value int64) (int64, error)
	Decrement(ctx context.Context, key string, value int64) (int64, error)
}

// Repository is the main cache implementation
type Repository struct {
	driver CacheDriver
	prefix string
	tags   []string
	mutex  sync.RWMutex
}

// NewRepository creates a new cache repository
func NewRepository(driver CacheDriver, prefix string) *Repository {
	return &Repository{
		driver: driver,
		prefix: prefix,
		tags:   make([]string, 0),
	}
}

// Get retrieves a value from the cache and deserializes it
func (r *Repository) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := r.driver.Get(ctx, r.formatKey(key))
	if err != nil {
		return err
	}

	if data == nil {
		return ErrCacheMiss
	}

	return json.Unmarshal(data, dest)
}

// Put stores a value in the cache with the given expiration
func (r *Repository) Put(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return r.driver.Put(ctx, r.formatKey(key), data, expiration)
}

// Has checks if a key exists in the cache
func (r *Repository) Has(ctx context.Context, key string) (bool, error) {
	_, err := r.driver.Get(ctx, r.formatKey(key))
	if err == ErrCacheMiss {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Forget removes a key from the cache
func (r *Repository) Forget(ctx context.Context, key string) error {
	return r.driver.Delete(ctx, r.formatKey(key))
}

// Flush removes all items from the cache
func (r *Repository) Flush(ctx context.Context) error {
	return r.driver.Flush(ctx)
}

// Forever stores a value in the cache permanently
func (r *Repository) Forever(ctx context.Context, key string, value interface{}) error {
	return r.Put(ctx, key, value, 0)
}

// Remember gets a value from cache or stores it if it doesn't exist
func (r *Repository) Remember(ctx context.Context, key string, expiration time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	// Try to get from cache first
	var result interface{}
	err := r.Get(ctx, key, &result)
	if err == nil {
		return result, nil
	}

	// If not in cache or error occurred, call callback
	if err == ErrCacheMiss {
		value, err := callback()
		if err != nil {
			return nil, err
		}

		// Store in cache
		putErr := r.Put(ctx, key, value, expiration)
		if putErr != nil {
			// Log the error but don't fail the request
			// In a real implementation, you'd use the logging system
		}

		return value, nil
	}

	return nil, err
}

// Increment increments a numeric value in the cache
func (r *Repository) Increment(ctx context.Context, key string, value int64) (int64, error) {
	return r.driver.Increment(ctx, r.formatKey(key), value)
}

// Decrement decrements a numeric value in the cache
func (r *Repository) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	return r.driver.Decrement(ctx, r.formatKey(key), value)
}

// GetMany retrieves multiple values from the cache
func (r *Repository) GetMany(ctx context.Context, keys []string) (map[string]interface{}, error) {
	formattedKeys := make([]string, len(keys))
	for i, key := range keys {
		formattedKeys[i] = r.formatKey(key)
	}

	data, err := r.driver.GetMany(ctx, formattedKeys)
	if err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for i, key := range keys {
		formattedKey := formattedKeys[i]
		if rawData, exists := data[formattedKey]; exists && rawData != nil {
			var value interface{}
			if err := json.Unmarshal(rawData, &value); err == nil {
				result[key] = value
			}
		}
	}

	return result, nil
}

// PutMany stores multiple values in the cache
func (r *Repository) PutMany(ctx context.Context, values map[string]interface{}, expiration time.Duration) error {
	data := make(map[string][]byte)

	for key, value := range values {
		serialized, err := json.Marshal(value)
		if err != nil {
			return err
		}
		data[r.formatKey(key)] = serialized
	}

	return r.driver.PutMany(ctx, data, expiration)
}

// Tags returns a new cache instance with the given tags
func (r *Repository) Tags(tags ...string) TaggedCache {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	newRepo := &Repository{
		driver: r.driver,
		prefix: r.prefix,
		tags:   append(r.tags, tags...),
	}

	return newRepo
}

// Prefix returns a new cache instance with the given prefix
func (r *Repository) Prefix(prefix string) Cache {
	return &Repository{
		driver: r.driver,
		prefix: r.formatPrefix(prefix),
		tags:   r.tags,
	}
}

// FlushTags removes all items with the given tags (for TaggedCache interface)
func (r *Repository) FlushTags(ctx context.Context, tags ...string) error {
	// This is a simplified implementation
	// In a real implementation, you'd need to track tagged keys
	return r.Flush(ctx)
}

// formatKey formats a cache key with prefix and tags
func (r *Repository) formatKey(key string) string {
	var fullKey string

	// Add prefix
	if r.prefix != "" {
		fullKey = r.prefix + ":"
	}

	// Add tags
	if len(r.tags) > 0 {
		for _, tag := range r.tags {
			fullKey += tag + ":"
		}
	}

	fullKey += key
	return fullKey
}

// formatPrefix formats a prefix
func (r *Repository) formatPrefix(prefix string) string {
	if r.prefix == "" {
		return prefix
	}
	return r.prefix + ":" + prefix
}
