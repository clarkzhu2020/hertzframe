package middleware

import (
	"context"
	"log"
	"time"

	happ "github.com/cloudwego/hertz/pkg/app"
)

// LoggingMiddleware logs incoming requests
func LoggingMiddleware() Middleware {
	return Func(func(ctx context.Context, c *happ.RequestContext, next func(ctx context.Context, c *happ.RequestContext)) {
		start := time.Now()

		// Call the next middleware/handler
		next(ctx, c)

		// Log the request after it's processed
		duration := time.Since(start)
		log.Printf("[%s] %s %s %d %v",
			c.ClientIP(),
			c.Request.Method(),
			c.Request.URI().Path(),
			c.Response.StatusCode(),
			duration)
	})
}

// CORSMiddleware adds CORS headers to responses
func CORSMiddleware() Middleware {
	return Func(func(ctx context.Context, c *happ.RequestContext, next func(ctx context.Context, c *happ.RequestContext)) {
		// Add CORS headers
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

		// Handle preflight requests
		if string(c.Request.Method()) == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		// Call the next middleware/handler
		next(ctx, c)
	})
}

// AuthMiddleware provides basic authentication
func AuthMiddleware() Middleware {
	return Func(func(ctx context.Context, c *happ.RequestContext, next func(ctx context.Context, c *happ.RequestContext)) {
		// Check for Authorization header
		auth := c.Request.Header.Get("Authorization")
		if auth == "" {
			c.AbortWithStatus(401)
			return
		}

		// In a real implementation, you would validate the token here
		// For now, we'll just check if it starts with "Bearer "
		if len(auth) < 7 || auth[:7] != "Bearer " {
			c.AbortWithStatus(401)
			return
		}

		// Call the next middleware/handler
		next(ctx, c)
	})
}

// ThrottleMiddleware limits requests per IP
func ThrottleMiddleware(maxRequests int, window time.Duration) Middleware {
	// In a real implementation, you would use a proper rate limiting library
	// This is a simplified version for demonstration
	return Func(func(ctx context.Context, c *happ.RequestContext, next func(ctx context.Context, c *happ.RequestContext)) {
		// In a real implementation, you would track requests per IP
		// For now, we'll just allow all requests

		// Call the next middleware/handler
		next(ctx, c)
	})
}
