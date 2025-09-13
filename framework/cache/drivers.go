package cache

import (
	"context"
	"encoding/json"
	"time"

	hertzframe_redis "hertzframe/framework/redis"

	"github.com/redis/go-redis/v9"
)

// RedisDriver implements CacheDriver for Redis
type RedisDriver struct {
	client *hertzframe_redis.RedisClient
	prefix string
}

// NewRedisDriver creates a new Redis cache driver
func NewRedisDriver(client *hertzframe_redis.RedisClient, prefix string) *RedisDriver {
	return &RedisDriver{
		client: client,
		prefix: prefix,
	}
}

// Get retrieves a value from Redis
func (d *RedisDriver) Get(ctx context.Context, key string) ([]byte, error) {
	value, err := d.client.Get(ctx, d.formatKey(key))
	if err == hertzframe_redis.ErrKeyNotFound {
		return nil, ErrCacheMiss
	}
	if err != nil {
		return nil, err
	}

	return []byte(value), nil
}

// Put stores a value in Redis
func (d *RedisDriver) Put(ctx context.Context, key string, value []byte, expiration time.Duration) error {
	return d.client.Set(ctx, d.formatKey(key), value, expiration)
}

// Delete removes a value from Redis
func (d *RedisDriver) Delete(ctx context.Context, key string) error {
	_, err := d.client.Del(ctx, d.formatKey(key))
	return err
}

// Flush removes all cached values
func (d *RedisDriver) Flush(ctx context.Context) error {
	if d.prefix == "" {
		return d.client.FlushDB(ctx)
	}

	// If we have a prefix, only delete keys with that prefix
	pattern := d.formatKey("*")
	keys, err := d.client.Keys(ctx, pattern)
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		_, err = d.client.Del(ctx, keys...)
		return err
	}

	return nil
}

// GetMany retrieves multiple values from Redis
func (d *RedisDriver) GetMany(ctx context.Context, keys []string) (map[string][]byte, error) {
	if len(keys) == 0 {
		return make(map[string][]byte), nil
	}

	// Use pipeline for efficiency
	pipe := d.client.Pipeline()
	cmds := make(map[string]*redis.StringCmd)

	for _, key := range keys {
		formattedKey := d.formatKey(key)
		cmds[formattedKey] = pipe.Get(ctx, formattedKey)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != hertzframe_redis.ErrKeyNotFound {
		return nil, err
	}

	result := make(map[string][]byte)
	for key, cmd := range cmds {
		val, err := cmd.Result()
		if err == nil {
			result[key] = []byte(val)
		}
		// Ignore redis.Nil errors (key not found)
	}

	return result, nil
}

// PutMany stores multiple values in Redis
func (d *RedisDriver) PutMany(ctx context.Context, values map[string][]byte, expiration time.Duration) error {
	if len(values) == 0 {
		return nil
	}

	// Use pipeline for efficiency
	pipe := d.client.Pipeline()

	for key, value := range values {
		pipe.Set(ctx, d.formatKey(key), value, expiration)
	}

	_, err := pipe.Exec(ctx)
	return err
}

// Increment increments a numeric value in Redis
func (d *RedisDriver) Increment(ctx context.Context, key string, value int64) (int64, error) {
	if value == 1 {
		return d.client.Incr(ctx, d.formatKey(key))
	}
	return d.client.IncrBy(ctx, d.formatKey(key), value)
}

// Decrement decrements a numeric value in Redis
func (d *RedisDriver) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	if value == 1 {
		return d.client.Decr(ctx, d.formatKey(key))
	}
	return d.client.DecrBy(ctx, d.formatKey(key), value)
}

// formatKey formats a cache key with prefix
func (d *RedisDriver) formatKey(key string) string {
	if d.prefix == "" {
		return key
	}
	return d.prefix + ":" + key
}

// ---
type MemoryDriver struct {
	store  map[string]*cacheItem
	prefix string
}

type cacheItem struct {
	Value      []byte
	Expiration time.Time
}

// NewMemoryDriver creates a new memory cache driver
func NewMemoryDriver(prefix string) *MemoryDriver {
	return &MemoryDriver{
		store:  make(map[string]*cacheItem),
		prefix: prefix,
	}
}

// Get retrieves a value from memory
func (d *MemoryDriver) Get(ctx context.Context, key string) ([]byte, error) {
	item, exists := d.store[d.formatKey(key)]
	if !exists {
		return nil, ErrCacheMiss
	}

	// Check expiration
	if !item.Expiration.IsZero() && time.Now().After(item.Expiration) {
		delete(d.store, d.formatKey(key))
		return nil, ErrCacheMiss
	}

	return item.Value, nil
}

// Put stores a value in memory
func (d *MemoryDriver) Put(ctx context.Context, key string, value []byte, expiration time.Duration) error {
	var exp time.Time
	if expiration > 0 {
		exp = time.Now().Add(expiration)
	}

	d.store[d.formatKey(key)] = &cacheItem{
		Value:      value,
		Expiration: exp,
	}

	return nil
}

// Delete removes a value from memory
func (d *MemoryDriver) Delete(ctx context.Context, key string) error {
	delete(d.store, d.formatKey(key))
	return nil
}

// Flush removes all cached values from memory
func (d *MemoryDriver) Flush(ctx context.Context) error {
	if d.prefix == "" {
		d.store = make(map[string]*cacheItem)
		return nil
	}

	// Only delete keys with our prefix
	prefix := d.prefix + ":"
	for key := range d.store {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(d.store, key)
		}
	}

	return nil
}

// GetMany retrieves multiple values from memory
func (d *MemoryDriver) GetMany(ctx context.Context, keys []string) (map[string][]byte, error) {
	result := make(map[string][]byte)

	for _, key := range keys {
		if value, err := d.Get(ctx, key); err == nil {
			result[d.formatKey(key)] = value
		}
	}

	return result, nil
}

// PutMany stores multiple values in memory
func (d *MemoryDriver) PutMany(ctx context.Context, values map[string][]byte, expiration time.Duration) error {
	for key, value := range values {
		if err := d.Put(ctx, key, value, expiration); err != nil {
			return err
		}
	}
	return nil
}

// Increment increments a numeric value in memory
func (d *MemoryDriver) Increment(ctx context.Context, key string, value int64) (int64, error) {
	formattedKey := d.formatKey(key)

	// Get current value
	var current int64 = 0
	if item, exists := d.store[formattedKey]; exists {
		// Check expiration
		if !item.Expiration.IsZero() && time.Now().After(item.Expiration) {
			delete(d.store, formattedKey)
		} else {
			// Try to parse as integer
			if err := json.Unmarshal(item.Value, &current); err != nil {
				current = 0
			}
		}
	}

	// Increment
	current += value

	// Store back
	data, _ := json.Marshal(current)
	d.store[formattedKey] = &cacheItem{
		Value:      data,
		Expiration: time.Time{}, // No expiration for increment operations
	}

	return current, nil
}

// Decrement decrements a numeric value in memory
func (d *MemoryDriver) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	return d.Increment(ctx, key, -value)
}

// formatKey formats a cache key with prefix
func (d *MemoryDriver) formatKey(key string) string {
	if d.prefix == "" {
		return key
	}
	return d.prefix + ":" + key
}
