package cache

import (
	"context"
	"sync"
	"time"
)

var (
	instance Cache
	once     sync.Once
	mutex    sync.RWMutex
)

// Initialize initializes the global cache instance
func Initialize(driver CacheDriver, prefix string) {
	once.Do(func() {
		instance = NewRepository(driver, prefix)
	})
}

// GetInstance returns the global cache instance
func GetInstance() Cache {
	mutex.RLock()
	defer mutex.RUnlock()

	if instance == nil {
		panic("Cache not initialized. Call cache.Initialize() first.")
	}
	return instance
}

// Get retrieves a value from the cache using the global instance
func Get(ctx context.Context, key string, dest interface{}) error {
	return GetInstance().Get(ctx, key, dest)
}

// Put stores a value in the cache using the global instance
func Put(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return GetInstance().Put(ctx, key, value, expiration)
}

// Has checks if a key exists in the cache using the global instance
func Has(ctx context.Context, key string) (bool, error) {
	return GetInstance().Has(ctx, key)
}

// Forget removes a key from the cache using the global instance
func Forget(ctx context.Context, key string) error {
	return GetInstance().Forget(ctx, key)
}

// Flush removes all items from the cache using the global instance
func Flush(ctx context.Context) error {
	return GetInstance().Flush(ctx)
}

// Forever stores a value in the cache permanently using the global instance
func Forever(ctx context.Context, key string, value interface{}) error {
	return GetInstance().Forever(ctx, key, value)
}

// Remember gets a value from cache or stores it if it doesn't exist using the global instance
func Remember(ctx context.Context, key string, expiration time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	return GetInstance().Remember(ctx, key, expiration, callback)
}

// Increment increments a numeric value in the cache using the global instance
func Increment(ctx context.Context, key string, value int64) (int64, error) {
	return GetInstance().Increment(ctx, key, value)
}

// Decrement decrements a numeric value in the cache using the global instance
func Decrement(ctx context.Context, key string, value int64) (int64, error) {
	return GetInstance().Decrement(ctx, key, value)
}

// GetMany retrieves multiple values from the cache using the global instance
func GetMany(ctx context.Context, keys []string) (map[string]interface{}, error) {
	return GetInstance().GetMany(ctx, keys)
}

// PutMany stores multiple values in the cache using the global instance
func PutMany(ctx context.Context, values map[string]interface{}, expiration time.Duration) error {
	return GetInstance().PutMany(ctx, values, expiration)
}

// Tags returns a new cache instance with the given tags using the global instance
func Tags(tags ...string) TaggedCache {
	return GetInstance().Tags(tags...)
}

// Prefix returns a new cache instance with the given prefix using the global instance
func Prefix(prefix string) Cache {
	return GetInstance().Prefix(prefix)
}

// Pull retrieves and removes a value from the cache
func Pull(ctx context.Context, key string, defaultValue interface{}) (interface{}, error) {
	var result interface{}
	err := Get(ctx, key, &result)
	if err == ErrCacheMiss {
		return defaultValue, nil
	}
	if err != nil {
		return nil, err
	}

	// Remove the key after retrieving
	_ = Forget(ctx, key)

	return result, nil
}

// Add stores a value in the cache only if the key doesn't already exist
func Add(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	exists, err := Has(ctx, key)
	if err != nil {
		return false, err
	}

	if exists {
		return false, nil
	}

	err = Put(ctx, key, value, expiration)
	return err == nil, err
}

// Many retrieves multiple values from the cache with default values
func Many(ctx context.Context, keys map[string]interface{}) (map[string]interface{}, error) {
	keyList := make([]string, 0, len(keys))
	for key := range keys {
		keyList = append(keyList, key)
	}

	result, err := GetMany(ctx, keyList)
	if err != nil {
		return nil, err
	}

	// Fill in defaults for missing keys
	for key, defaultValue := range keys {
		if _, exists := result[key]; !exists {
			result[key] = defaultValue
		}
	}

	return result, nil
}
