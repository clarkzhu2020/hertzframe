package middleware

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
)

// Auth is a middleware function
func Auth() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// Add your middleware logic here
		
		// Continue to next middleware/handler
		c.Next(ctx)
	}
}
