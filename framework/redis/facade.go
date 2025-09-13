package redis

import (
	"context"
	"sync"

	"hertzframe/framework/container"
)

var (
	instance *RedisClient
	once     sync.Once
)

// Initialize initializes the global Redis instance
func Initialize(config *Config) error {
	var err error
	once.Do(func() {
		instance = NewRedisClient(config)

		// Test the connection
		ctx := context.Background()
		err = instance.Ping(ctx)
		if err != nil {
			err = ErrConnectionFailed
			return
		}
	})
	return err
}

// GetInstance returns the global Redis instance
func GetInstance() *RedisClient {
	if instance == nil {
		panic("Redis not initialized. Call redis.Initialize() first.")
	}
	return instance
}

// Get retrieves a value by key using the global instance
func Get(ctx context.Context, key string) (string, error) {
	return GetInstance().Get(ctx, key)
}

// Set stores a key-value pair using the global instance
func Set(ctx context.Context, key string, value interface{}, expiration interface{}) error {
	duration, err := parseDuration(expiration)
	if err != nil {
		return err
	}
	return GetInstance().Set(ctx, key, value, duration)
}

// Del deletes keys using the global instance
func Del(ctx context.Context, keys ...string) (int64, error) {
	return GetInstance().Del(ctx, keys...)
}

// Exists checks if keys exist using the global instance
func Exists(ctx context.Context, keys ...string) (int64, error) {
	return GetInstance().Exists(ctx, keys...)
}

// Incr increments a key using the global instance
func Incr(ctx context.Context, key string) (int64, error) {
	return GetInstance().Incr(ctx, key)
}

// Decr decrements a key using the global instance
func Decr(ctx context.Context, key string) (int64, error) {
	return GetInstance().Decr(ctx, key)
}

// HGet gets a hash field using the global instance
func HGet(ctx context.Context, key, field string) (string, error) {
	return GetInstance().HGet(ctx, key, field)
}

// HSet sets a hash field using the global instance
func HSet(ctx context.Context, key string, values ...interface{}) (int64, error) {
	return GetInstance().HSet(ctx, key, values...)
}

// HGetAll gets all hash fields using the global instance
func HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return GetInstance().HGetAll(ctx, key)
}

// LPush prepends to a list using the global instance
func LPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	return GetInstance().LPush(ctx, key, values...)
}

// RPush appends to a list using the global instance
func RPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	return GetInstance().RPush(ctx, key, values...)
}

// LPop pops from the left of a list using the global instance
func LPop(ctx context.Context, key string) (string, error) {
	return GetInstance().LPop(ctx, key)
}

// RPop pops from the right of a list using the global instance
func RPop(ctx context.Context, key string) (string, error) {
	return GetInstance().RPop(ctx, key)
}

// Keys returns all keys matching a pattern using the global instance
func Keys(ctx context.Context, pattern string) ([]string, error) {
	return GetInstance().Keys(ctx, pattern)
}

// Publish publishes a message using the global instance
func Publish(ctx context.Context, channel string, message interface{}) error {
	return GetInstance().Publish(ctx, channel, message)
}

// Subscribe subscribes to channels using the global instance
func Subscribe(ctx context.Context, channels ...string) {
	GetInstance().Subscribe(ctx, channels...)
}

// GetClient returns the underlying Redis client
func GetClient() *RedisClient {
	return GetInstance()
}

// Close closes the Redis connection
func Close() error {
	if instance != nil {
		return instance.Close()
	}
	return nil
}

// RegisterInContainer registers Redis service in the container
func RegisterInContainer(c *container.Container, config *Config) error {
	// Initialize Redis client
	err := Initialize(config)
	if err != nil {
		return err
	}

	// Bind Redis client to container
	c.Bind("redis", instance)

	return nil
}
