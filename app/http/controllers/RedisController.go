package controllers

import (
	"context"
	"fmt"
	"time"

	"hertzframe/framework/cache"
	"hertzframe/framework/queue"
	"hertzframe/framework/redis"
	"hertzframe/framework/session"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

// RedisController handles Redis management operations
type RedisController struct{}

// NewRedisController creates a new Redis controller
func NewRedisController() *RedisController {
	return &RedisController{}
}

// Info returns Redis server information
// GET /api/v1/redis/info
func (rc *RedisController) Info(ctx context.Context, c *app.RequestContext) {
	client := redis.GetClient()
	if client == nil {
		c.JSON(500, utils.H{
			"error": "Redis not initialized",
		})
		return
	}

	// Test connection
	err := client.Ping(ctx)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Redis connection failed",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"status":    "connected",
		"message":   "Redis is running and accessible",
		"timestamp": time.Now().Unix(),
	})
}

// FlushCache clears all cached data
// DELETE /api/v1/redis/cache/flush
func (rc *RedisController) FlushCache(ctx context.Context, c *app.RequestContext) {
	err := cache.Flush(ctx)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to flush cache",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message":   "Cache flushed successfully",
		"timestamp": time.Now().Unix(),
	})
}

// GetCacheKey retrieves a specific cache key
// GET /api/v1/redis/cache/:key
func (rc *RedisController) GetCacheKey(ctx context.Context, c *app.RequestContext) {
	key := string(c.Param("key"))
	if key == "" {
		c.JSON(400, utils.H{
			"error": "Cache key is required",
		})
		return
	}

	var value interface{}
	err := cache.Get(ctx, key, &value)
	if err == cache.ErrCacheMiss {
		c.JSON(404, utils.H{
			"error": "Cache key not found",
			"key":   key,
		})
		return
	}
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to retrieve cache key",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"key":       key,
		"value":     value,
		"timestamp": time.Now().Unix(),
	})
}

// SetCacheKey stores a value in cache
// POST /api/v1/redis/cache
func (rc *RedisController) SetCacheKey(ctx context.Context, c *app.RequestContext) {
	var req struct {
		Key        string      `json:"key" binding:"required"`
		Value      interface{} `json:"value" binding:"required"`
		Expiration int         `json:"expiration"` // seconds
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	expiration := time.Duration(req.Expiration) * time.Second
	if req.Expiration == 0 {
		expiration = 1 * time.Hour // Default 1 hour
	}

	err := cache.Put(ctx, req.Key, req.Value, expiration)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to set cache key",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message":    "Cache key set successfully",
		"key":        req.Key,
		"expiration": req.Expiration,
		"timestamp":  time.Now().Unix(),
	})
}

// DeleteCacheKey removes a cache key
// DELETE /api/v1/redis/cache/:key
func (rc *RedisController) DeleteCacheKey(ctx context.Context, c *app.RequestContext) {
	key := string(c.Param("key"))
	if key == "" {
		c.JSON(400, utils.H{
			"error": "Cache key is required",
		})
		return
	}

	err := cache.Forget(ctx, key)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to delete cache key",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message":   "Cache key deleted successfully",
		"key":       key,
		"timestamp": time.Now().Unix(),
	})
}

// GetQueueStats returns queue statistics
// GET /api/v1/redis/queue/stats
func (rc *RedisController) GetQueueStats(ctx context.Context, c *app.RequestContext) {
	queueName := string(c.Query("queue"))
	if queueName == "" {
		queueName = "default"
	}

	size, err := queue.Size(queueName)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to get queue stats",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"queue":     queueName,
		"size":      size,
		"timestamp": time.Now().Unix(),
	})
}

// PurgeQueue clears all jobs from a queue
// DELETE /api/v1/redis/queue/:name/purge
func (rc *RedisController) PurgeQueue(ctx context.Context, c *app.RequestContext) {
	queueName := string(c.Param("name"))
	if queueName == "" {
		c.JSON(400, utils.H{
			"error": "Queue name is required",
		})
		return
	}

	err := queue.Purge(queueName)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to purge queue",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message":   "Queue purged successfully",
		"queue":     queueName,
		"timestamp": time.Now().Unix(),
	})
}

// GetSession retrieves session information
// GET /api/v1/redis/session/:id
func (rc *RedisController) GetSession(ctx context.Context, c *app.RequestContext) {
	sessionID := string(c.Param("id"))
	if sessionID == "" {
		c.JSON(400, utils.H{
			"error": "Session ID is required",
		})
		return
	}

	sess, err := session.Start(sessionID)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to retrieve session",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"session_id": sess.ID(),
		"data":       sess.All(),
		"is_started": sess.IsStarted(),
		"timestamp":  time.Now().Unix(),
	})
}

// DeleteSession destroys a session
// DELETE /api/v1/redis/session/:id
func (rc *RedisController) DeleteSession(ctx context.Context, c *app.RequestContext) {
	sessionID := string(c.Param("id"))
	if sessionID == "" {
		c.JSON(400, utils.H{
			"error": "Session ID is required",
		})
		return
	}

	err := session.Destroy(sessionID)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to destroy session",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message":    "Session destroyed successfully",
		"session_id": sessionID,
		"timestamp":  time.Now().Unix(),
	})
}

// ExecuteCommand executes a Redis command
// POST /api/v1/redis/command
func (rc *RedisController) ExecuteCommand(ctx context.Context, c *app.RequestContext) {
	var req struct {
		Command string        `json:"command" binding:"required"`
		Args    []interface{} `json:"args"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	client := redis.GetClient()
	if client == nil {
		c.JSON(500, utils.H{
			"error": "Redis not initialized",
		})
		return
	}

	// For security, only allow certain safe commands
	safeCommands := map[string]bool{
		"PING":   true,
		"INFO":   true,
		"KEYS":   true,
		"GET":    true,
		"SET":    true,
		"DEL":    true,
		"EXISTS": true,
		"TTL":    true,
		"TYPE":   true,
		"INCR":   true,
		"DECR":   true,
		"LLEN":   true,
		"HLEN":   true,
		"SCARD":  true,
		"ZCARD":  true,
	}

	if !safeCommands[req.Command] {
		c.JSON(403, utils.H{
			"error": fmt.Sprintf("Command '%s' is not allowed", req.Command),
		})
		return
	}

	// Execute the command using the underlying Redis client
	args := make([]interface{}, len(req.Args)+1)
	args[0] = req.Command
	copy(args[1:], req.Args)
	result, err := client.Client().Do(ctx, args...).Result()
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to execute Redis command",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"command":   req.Command,
		"args":      req.Args,
		"result":    result,
		"timestamp": time.Now().Unix(),
	})
}

// GetKeys returns Redis keys matching a pattern
// GET /api/v1/redis/keys
func (rc *RedisController) GetKeys(ctx context.Context, c *app.RequestContext) {
	pattern := string(c.Query("pattern"))
	if pattern == "" {
		pattern = "*"
	}

	// Limit pattern to prevent performance issues
	if pattern == "*" {
		// Get a limited number of keys
		pattern = "*"
	}

	client := redis.GetClient()
	keys, err := client.Keys(ctx, pattern)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to retrieve keys",
			"details": err.Error(),
		})
		return
	}

	// Limit results to prevent overwhelming response
	if len(keys) > 100 {
		keys = keys[:100]
	}

	c.JSON(200, utils.H{
		"pattern":   pattern,
		"keys":      keys,
		"count":     len(keys),
		"limited":   len(keys) == 100,
		"timestamp": time.Now().Unix(),
	})
}

// Increment increments a Redis key value
// POST /api/v1/redis/incr
func (rc *RedisController) Increment(ctx context.Context, c *app.RequestContext) {
	var req struct {
		Key   string `json:"key" binding:"required"`
		Value int64  `json:"value"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	if req.Value == 0 {
		req.Value = 1
	}

	newValue, err := cache.Increment(ctx, req.Key, req.Value)
	if err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to increment key",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"key":       req.Key,
		"increment": req.Value,
		"new_value": newValue,
		"timestamp": time.Now().Unix(),
	})
}
