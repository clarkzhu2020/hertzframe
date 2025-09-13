package middleware

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
)

// AuthMiddleware implements authentication middleware
type AuthMiddleware struct{}

// NewAuth creates a new auth middleware instance
func NewAuth() *AuthMiddleware {
	return &AuthMiddleware{}
}

// Handle implements the Middleware interface
func (a *AuthMiddleware) Handle(ctx context.Context, c *app.RequestContext, next func(ctx context.Context, c *app.RequestContext)) {
	// Add your authentication logic here
	// For now, just pass through
	next(ctx, c)
}

// Auth is a middleware function (backward compatibility)
func Auth() app.HandlerFunc {
	auth := NewAuth()
	return func(ctx context.Context, c *app.RequestContext) {
		auth.Handle(ctx, c, func(ctx context.Context, c *app.RequestContext) {
			c.Next(ctx)
		})
	}
}
