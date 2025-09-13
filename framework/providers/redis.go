package providers

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"hertzframe/framework/cache"
	"hertzframe/framework/config"
	"hertzframe/framework/queue"
	"hertzframe/framework/redis"
	"hertzframe/framework/session"
)

// RedisServiceProvider registers Redis services
type RedisServiceProvider struct{}

// Register registers Redis services
func (rsp *RedisServiceProvider) Register() error {
	// Initialize Redis with default configuration
	redisConfig := &redis.Config{
		Host:     getConfigString("redis.host", "127.0.0.1"),
		Port:     getConfigString("redis.port", "6379"),
		Password: getConfigString("redis.password", ""),
		Database: getConfigInt("redis.database", 0),
		PoolSize: getConfigInt("redis.pool_size", 20),
	}

	// Initialize Redis connection
	err := redis.Initialize(redisConfig)
	if err != nil {
		return fmt.Errorf("failed to initialize Redis: %v", err)
	}

	return nil
}

// Boot initializes Redis services
func (rsp *RedisServiceProvider) Boot() error {
	// Test Redis connection
	client := redis.GetClient()
	ctx := context.Background()
	if err := client.Ping(ctx); err != nil {
		return fmt.Errorf("failed to connect to Redis: %v", err)
	}

	fmt.Println("✅ Redis connection established successfully")

	// Initialize cache if Redis is configured as cache driver
	cacheDriver := getConfigString("cache.driver", "memory")
	if cacheDriver == "redis" {
		redisClient := redis.GetClient()
		prefix := getConfigString("cache.prefix", "hertzframe_cache")
		redisCacheDriver := cache.NewRedisDriver(redisClient, prefix)
		cache.Initialize(redisCacheDriver, prefix)
		fmt.Println("✅ Redis cache driver initialized")
	}

	// Initialize queue if Redis is configured as queue driver
	queueConnection := getConfigString("queue.connection", "memory")
	if queueConnection == "redis" {
		redisClient := redis.GetClient()
		prefix := getConfigString("queue.prefix", "queues")
		redisQueueDriver := queue.NewRedisDriver(redisClient, prefix)
		defaultQueue := getConfigString("queue.default", "default")

		// Create and register queue manager
		queueManager := queue.NewQueue(redisQueueDriver, defaultQueue)

		// Initialize facade
		queue.InitializeWithManager(queueManager)
		fmt.Println("✅ Redis queue driver initialized")
	}

	// Initialize session if Redis is configured as session driver
	sessionDriver := getConfigString("session.driver", "file")
	if sessionDriver == "redis" {
		redisClient := redis.GetClient()
		prefix := getConfigString("session.prefix", "sessions")
		redisSessionDriver := session.NewRedisDriver(redisClient, prefix)
		sessionName := getConfigString("session.name", "hertzframe_session")
		sessionLifetimeMinutes := getConfigInt("session.lifetime", 120)
		sessionLifetime := time.Duration(sessionLifetimeMinutes) * time.Minute

		session.Initialize(redisSessionDriver, sessionName, sessionLifetime)
		fmt.Println("✅ Redis session driver initialized")
	}

	return nil
}

// getConfigString gets a string config value with default
func getConfigString(key string, defaultValue string) string {
	if config.IsSet(key) {
		return config.GetString(key)
	}
	return defaultValue
}

// getConfigInt gets an int config value with default
func getConfigInt(key string, defaultValue int) int {
	if config.IsSet(key) {
		return config.GetInt(key)
	}
	return defaultValue
}

// parseRedisDB converts database configuration to integer
func parseRedisDB(dbConfig interface{}) int {
	switch db := dbConfig.(type) {
	case int:
		return db
	case string:
		if parsed, err := strconv.Atoi(db); err == nil {
			return parsed
		}
		return 0
	default:
		return 0
	}
}
