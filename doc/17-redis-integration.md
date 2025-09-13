# Redis Integration Guide

HertzFrame provides comprehensive Redis integration for caching, queueing, and session management. This guide explains how to configure and use Redis services in your HertzFrame applications.

## Table of Contents
- [Overview](#overview)
- [Configuration](#configuration)
- [Redis Client](#redis-client)
- [Cache Service](#cache-service)
- [Queue Service](#queue-service)
- [Session Service](#session-service)
- [REST API](#rest-api)
- [Advanced Features](#advanced-features)
- [Examples](#examples)

## Overview

### What is Redis?

Redis is an in-memory data structure store that can be used as a database, cache, and message broker. HertzFrame integrates Redis to provide:

- **High-Performance Caching**: Store frequently accessed data in memory
- **Reliable Queue System**: Process background jobs with persistence
- **Session Management**: Store user sessions with automatic expiration
- **Data Structures**: Support for strings, hashes, lists, sets, and sorted sets

### HertzFrame Redis Features

- **Multiple Drivers**: Support for Redis, memory, and file-based storage
- **Facade Pattern**: Simple, unified API across all services
- **Service Provider**: Automatic registration and configuration
- **REST API**: HTTP endpoints for Redis management
- **Connection Pooling**: Efficient connection management
- **Error Handling**: Comprehensive error handling and recovery

## Configuration

### Environment Variables

Configure Redis settings in your `.env` file:

```bash
# Redis Configuration
REDIS_HOST=127.0.0.1
REDIS_PASSWORD=
REDIS_PORT=6379
REDIS_DB=0
REDIS_POOL_SIZE=20

# Queue Configuration
QUEUE_CONNECTION=redis  # memory, redis
QUEUE_DEFAULT=default
QUEUE_PREFIX=queues

# Cache Configuration
CACHE_DRIVER=redis  # memory, redis
CACHE_PREFIX=hertzframe_cache
CACHE_DEFAULT_TTL=3600

# Session Configuration
SESSION_DRIVER=redis  # file, redis, memory
SESSION_NAME=hertzframe_session
SESSION_LIFETIME=120
SESSION_ENCRYPT=false
SESSION_PREFIX=sessions
```

### YAML Configuration

Redis settings in `config/app.yaml`:

```yaml
redis:
  host: "127.0.0.1"
  port: "6379"
  password: ""
  database: "0"
  pool_size: 20

queue:
  connection: "redis"  # memory, redis
  default: "default"
  prefix: "queues"

cache:
  driver: "redis"  # memory, redis
  prefix: "hertzframe_cache"
  default_ttl: 3600  # 1 hour in seconds

session:
  driver: "redis"  # file, redis, memory
  name: "hertzframe_session"
  lifetime: 120  # minutes
  encrypt: false
  prefix: "sessions"
```

## Redis Client

### Basic Usage

```go
import (
    "context"
    "hertzframe/framework/redis"
)

// Get Redis client instance
client := redis.GetClient()

// Basic operations
ctx := context.Background()

// Set a key
err := client.Set(ctx, "key", "value", 5*time.Minute)

// Get a key
value, err := client.Get(ctx, "key")

// Delete a key
count, err := client.Del(ctx, "key")

// Check if key exists
exists, err := client.Exists(ctx, "key")
```

### Data Structures

```go
// Strings
client.Set(ctx, "counter", "1", 0)
client.Incr(ctx, "counter")
client.IncrBy(ctx, "counter", 10)

// Hashes
client.HSet(ctx, "user:1", "name", "John", "email", "john@example.com")
name, err := client.HGet(ctx, "user:1", "name")
userData, err := client.HGetAll(ctx, "user:1")

// Lists
client.LPush(ctx, "tasks", "task1", "task2")
client.RPush(ctx, "tasks", "task3")
task, err := client.LPop(ctx, "tasks")
length, err := client.LLen(ctx, "tasks")

// Sets
client.SAdd(ctx, "tags", "go", "redis", "hertz")
members, err := client.SMembers(ctx, "tags")
isMember, err := client.SIsMember(ctx, "tags", "go")

// Sorted Sets
client.ZAdd(ctx, "scores", redis.Z{Score: 100, Member: "player1"})
client.ZAdd(ctx, "scores", redis.Z{Score: 200, Member: "player2"})
topScores, err := client.ZRangeWithScores(ctx, "scores", 0, 10)
```

### Pipeline Operations

```go
// Use pipeline for batch operations
pipe := client.Pipeline()
pipe.Set(ctx, "key1", "value1", 0)
pipe.Set(ctx, "key2", "value2", 0)
pipe.Incr(ctx, "counter")
results, err := pipe.Exec(ctx)
```

## Cache Service

### Basic Caching

```go
import (
    "context"
    "time"
    "hertzframe/framework/cache"
)

ctx := context.Background()

// Store data in cache
err := cache.Put(ctx, "user:123", userData, 1*time.Hour)

// Retrieve data from cache
var user User
err := cache.Get(ctx, "user:123", &user)
if err == cache.ErrCacheMiss {
    // Key not found in cache
    user = fetchUserFromDatabase(123)
    cache.Put(ctx, "user:123", user, 1*time.Hour)
}

// Check if key exists
exists, err := cache.Has(ctx, "user:123")

// Remove from cache
err = cache.Forget(ctx, "user:123")

// Clear all cache
err = cache.Flush(ctx)
```

### Advanced Caching

```go
// Store permanently (no expiration)
err := cache.Forever(ctx, "config:app", appConfig)

// Remember pattern (get or store)
userData, err := cache.Remember(ctx, "user:123", 1*time.Hour, func() (interface{}, error) {
    return fetchUserFromDatabase(123), nil
})

// Increment/Decrement numeric values
newValue, err := cache.Increment(ctx, "page_views", 1)
newValue, err := cache.Decrement(ctx, "stock:item123", 1)

// Multiple operations
values := map[string]interface{}{
    "key1": "value1",
    "key2": "value2",
}
err = cache.PutMany(ctx, values, 1*time.Hour)

keys := []string{"key1", "key2", "key3"}
results, err := cache.GetMany(ctx, keys)
```

### Tagged Caching

```go
// Cache with tags
taggedCache := cache.Tags("users", "profiles")
err = taggedCache.Put(ctx, "user:123", userData, 1*time.Hour)

// Flush specific tags
err = taggedCache.FlushTags(ctx, "users")

// Prefixed cache
prefixedCache := cache.Prefix("api:v1")
err = prefixedCache.Put(ctx, "user:123", userData, 1*time.Hour)
```

## Queue Service

### Basic Queuing

```go
import (
    "hertzframe/framework/queue"
    "hertzframe/app/jobs"
)

// Create and dispatch a job
emailJob := jobs.NewSendEmailJob("user@example.com", "Welcome!", "Welcome to our service")
err := queue.Dispatch(emailJob)

// Dispatch to specific queue
err = queue.DispatchOn("high_priority", emailJob)

// Delay job execution
err = queue.Later(5*time.Minute, emailJob)

// Get queue statistics
size, err := queue.Size("default")
```

### Creating Jobs

```go
package jobs

import (
    "context"
    "fmt"
    "time"
    "hertzframe/framework/queue"
)

type ProcessDataJob struct {
    *queue.BaseJob
    UserID    int    `json:"user_id"`
    Data      string `json:"data"`
    BatchSize int    `json:"batch_size"`
}

func NewProcessDataJob(userID int, data string) *ProcessDataJob {
    return &ProcessDataJob{
        BaseJob:   queue.NewBaseJob("ProcessDataJob", "data_processing"),
        UserID:    userID,
        Data:      data,
        BatchSize: 100,
    }
}

func (job *ProcessDataJob) Handle() error {
    fmt.Printf("Processing data for user %d: %s\n", job.UserID, job.Data)
    
    // Simulate processing
    time.Sleep(2 * time.Second)
    
    fmt.Printf("Data processing completed for user %d\n", job.UserID)
    return nil
}

func (job *ProcessDataJob) GetMaxRetries() int {
    return 3
}
```

### Queue Workers

```go
// Start queue workers
worker := queue.StartWorker("default", 5) // 5 concurrent workers

// Stop workers
queue.StopWorker("default")
queue.StopAllWorkers()

// Worker with custom configuration
worker := queue.NewWorker(queueInstance, "high_priority", 10)
worker.SetMaxJobs(1000)
worker.SetIdleTimeout(30 * time.Second)
go worker.Start()
```

## Session Service

### Basic Session Usage

```go
import (
    "hertzframe/framework/session"
)

// Start or resume a session
sess, err := session.Start("session_id_123")

// Store data
sess.Put("user_id", 123)
sess.Put("username", "john_doe")

// Retrieve data
userID := sess.Get("user_id")
username := sess.Get("username")

// Check if key exists
if sess.Has("user_id") {
    // User is logged in
}

// Remove data
sess.Forget("temp_data")

// Clear all session data
sess.Flush()

// Save session
err = sess.Save()
```

### Flash Messages

```go
// Store flash message for next request
sess.Flash("success", "User created successfully!")
sess.Flash("error", "Validation failed")

// Store flash message for current request
sess.FlashNow("info", "Processing your request...")

// Retrieve flash messages
flashBag := sess.GetFlashBag()
if success, ok := flashBag["success"]; ok {
    fmt.Println("Success:", success)
}
```

### Session Management

```go
// Regenerate session ID (security)
err = sess.Regenerate()

// Destroy session
err = sess.Invalidate()

// Set custom lifetime
sess.SetMaxInactiveInterval(2 * time.Hour)

// Get session info
sessionID := sess.ID()
isStarted := sess.IsStarted()
allData := sess.All()
```

### Session Middleware (example)

```go
func SessionMiddleware() happ.HandlerFunc {
    return func(ctx context.Context, c *happ.RequestContext) {
        // Get session ID from cookie
        sessionID := string(c.Cookie("hertzframe_session"))
        
        // Start session
        sess, err := session.Start(sessionID)
        if err != nil {
            c.AbortWithStatus(500)
            return
        }
        
        // Set current session for facades
        session.SetCurrentSession(sess)
        
        // Continue with request
        c.Next(ctx)
        
        // Save session after request
        sess.Save()
        
        // Set session cookie
        c.SetCookie("hertzframe_session", sess.ID(), 7200, "/", "", false, true)
    }
}
```

## REST API

### Redis Management Endpoints

#### Get Redis Info
```bash
GET /api/v1/redis/info
```

Response:
```json
{
    "status": "connected",
    "message": "Redis is running and accessible",
    "timestamp": 1645123456
}
```

#### Execute Redis Command
```bash
POST /api/v1/redis/command
Content-Type: application/json

{
    "command": "PING",
    "args": []
}
```

#### Get Redis Keys
```bash
GET /api/v1/redis/keys?pattern=user:*
```

### Cache Management Endpoints

#### Get Cache Value
```bash
GET /api/v1/redis/cache/user:123
```

#### Set Cache Value
```bash
POST /api/v1/redis/cache
Content-Type: application/json

{
    "key": "user:123",
    "value": {"name": "John", "email": "john@example.com"},
    "expiration": 3600
}
```

#### Delete Cache Key
```bash
DELETE /api/v1/redis/cache/user:123
```

#### Flush All Cache
```bash
DELETE /api/v1/redis/cache/flush
```

### Queue Management Endpoints

#### Get Queue Stats
```bash
GET /api/v1/redis/queue/stats?queue=default
```

#### Purge Queue
```bash
DELETE /api/v1/redis/queue/default/purge
```

### Session Management Endpoints

#### Get Session Data
```bash
GET /api/v1/redis/session/sess_123456
```

#### Delete Session
```bash
DELETE /api/v1/redis/session/sess_123456
```

## Advanced Features

### Connection Pooling

```go
// Redis client automatically manages connection pooling
// Configure pool size in config
redis:
  pool_size: 50  # Maximum 50 connections
```

### Pub/Sub Messaging

```go
// Publisher
err := client.Publish(ctx, "notifications", "New message")

// Subscriber
pubsub := client.Subscribe(ctx, "notifications")
defer pubsub.Close()

for msg := range pubsub.Channel() {
    fmt.Printf("Received: %s\n", msg.Payload)
}
```

### Distributed Locking

```go
// Acquire lock
acquired, err := client.SetNX(ctx, "lock:resource", "locked", 10*time.Second)
if !acquired {
    return errors.New("resource is locked")
}

// Do work...

// Release lock
client.Del(ctx, "lock:resource")
```

### Lua Scripts

```go
// Execute Lua script
script := `
    local key = KEYS[1]
    local value = ARGV[1]
    local ttl = ARGV[2]
    
    redis.call('SET', key, value)
    redis.call('EXPIRE', key, ttl)
    return redis.call('GET', key)
`

result, err := client.Client().Eval(ctx, script, []string{"mykey"}, "myvalue", 60).Result()
```

## Examples

### Example 1: User Session Management

```go
func LoginHandler(ctx context.Context, c *happ.RequestContext) {
    // Validate user credentials...
    user := authenticateUser(email, password)
    
    // Start new session
    sess, err := session.Start("")
    if err != nil {
        c.JSON(500, utils.H{"error": "Session error"})
        return
    }
    
    // Store user data
    sess.Put("user_id", user.ID)
    sess.Put("username", user.Username)
    sess.Put("email", user.Email)
    sess.Put("logged_in_at", time.Now())
    
    // Flash success message
    sess.Flash("success", "Login successful!")
    
    // Save session
    err = sess.Save()
    if err != nil {
        c.JSON(500, utils.H{"error": "Failed to save session"})
        return
    }
    
    // Set session cookie
    c.SetCookie("hertzframe_session", sess.ID(), 7200, "/", "", false, true)
    
    c.JSON(200, utils.H{
        "message": "Login successful",
        "session_id": sess.ID(),
    })
}
```

### Example 2: Caching Database Queries

```go
func GetUser(ctx context.Context, userID int) (*User, error) {
    cacheKey := fmt.Sprintf("user:%d", userID)
    
    // Try to get from cache first
    var user User
    err := cache.Get(ctx, cacheKey, &user)
    if err == nil {
        return &user, nil
    }
    
    // If not in cache, get from database
    user, err = database.GetUser(userID)
    if err != nil {
        return nil, err
    }
    
    // Store in cache for future requests
    cache.Put(ctx, cacheKey, user, 15*time.Minute)
    
    return &user, nil
}

func UpdateUser(ctx context.Context, userID int, data UserUpdateData) error {
    // Update in database
    err := database.UpdateUser(userID, data)
    if err != nil {
        return err
    }
    
    // Invalidate cache
    cacheKey := fmt.Sprintf("user:%d", userID)
    cache.Forget(ctx, cacheKey)
    
    // Also invalidate related cache
    cache.Tags("users").FlushTags(ctx, "users")
    
    return nil
}
```

### Example 3: Background Job Processing

```go
// Job definition
type SendWelcomeEmailJob struct {
    *queue.BaseJob
    UserID    int    `json:"user_id"`
    UserEmail string `json:"user_email"`
    UserName  string `json:"user_name"`
}

func NewSendWelcomeEmailJob(userID int, email, name string) *SendWelcomeEmailJob {
    return &SendWelcomeEmailJob{
        BaseJob:   queue.NewBaseJob("SendWelcomeEmailJob", "emails"),
        UserID:    userID,
        UserEmail: email,
        UserName:  name,
    }
}

func (job *SendWelcomeEmailJob) Handle() error {
    // Send welcome email
    return mail.SendWelcomeEmail(job.UserEmail, job.UserName)
}

// Usage in controller
func RegisterUser(ctx context.Context, c *happ.RequestContext) {
    // Create user...
    user := createUser(userData)
    
    // Queue welcome email
    welcomeJob := NewSendWelcomeEmailJob(user.ID, user.Email, user.Name)
    err := queue.Dispatch(welcomeJob)
    if err != nil {
        log.Printf("Failed to queue welcome email: %v", err)
    }
    
    // Queue account setup tasks
    setupJob := NewAccountSetupJob(user.ID)
    err = queue.Later(5*time.Minute, setupJob)
    if err != nil {
        log.Printf("Failed to queue setup job: %v", err)
    }
    
    c.JSON(201, utils.H{
        "message": "User registered successfully",
        "user_id": user.ID,
    })
}
```

### Example 4: Rate Limiting

```go
func RateLimitMiddleware(limit int, window time.Duration) happ.HandlerFunc {
    return func(ctx context.Context, c *happ.RequestContext) {
        // Get client IP
        clientIP := c.ClientIP()
        key := fmt.Sprintf("rate_limit:%s", clientIP)
        
        // Increment counter
        count, err := cache.Increment(ctx, key, 1)
        if err != nil {
            c.AbortWithStatus(500)
            return
        }
        
        // Set expiration on first request
        if count == 1 {
            cache.Put(ctx, key, count, window)
        }
        
        // Check if limit exceeded
        if count > int64(limit) {
            c.JSON(429, utils.H{
                "error": "Rate limit exceeded",
                "limit": limit,
                "window": window.String(),
            })
            c.Abort()
            return
        }
        
        // Add rate limit headers
        c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
        c.Header("X-RateLimit-Remaining", strconv.FormatInt(int64(limit)-count, 10))
        
        c.Next(ctx)
    }
}
```

## Best Practices

1. **Connection Management**: Use connection pooling and configure appropriate pool sizes
2. **Error Handling**: Always handle Redis connection failures gracefully
3. **Key Naming**: Use consistent, descriptive key naming conventions
4. **Expiration**: Set appropriate TTL values to prevent memory bloat
5. **Serialization**: Use efficient serialization formats (JSON, MessagePack)
6. **Monitoring**: Monitor Redis memory usage and performance metrics
7. **Security**: Use Redis AUTH and secure network connections
8. **Backup**: Implement regular backup strategies for persistent data

## Troubleshooting

### Common Issues

1. **Connection Refused**: Check Redis server is running and accessible
2. **Memory Issues**: Monitor Redis memory usage and set maxmemory policies
3. **Performance**: Use pipelining for batch operations
4. **Persistence**: Configure Redis persistence (RDB/AOF) appropriately

### Debug Mode

Enable debug logging to troubleshoot Redis operations:

```bash
LOG_LEVEL=debug
REDIS_DEBUG=true
```

---

The HertzFrame Redis integration provides a comprehensive, high-performance solution for caching, queueing, and session management. Whether you need simple key-value storage or complex data structures, the Redis integration provides the tools and abstractions needed for building scalable applications.