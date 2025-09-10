package http

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
)

// Kernel handles HTTP requests and middleware
type Kernel struct {
	middleware []app.HandlerFunc
}

// NewKernel creates a new HTTP kernel
func NewKernel() *Kernel {
	return &Kernel{
		middleware: make([]app.HandlerFunc, 0),
	}
}

// AddMiddleware adds middleware to the kernel
func (k *Kernel) AddMiddleware(middleware ...app.HandlerFunc) {
	k.middleware = append(k.middleware, middleware...)
}

// GetMiddleware returns all registered middleware
func (k *Kernel) GetMiddleware() []app.HandlerFunc {
	return k.middleware
}

// Handle processes an HTTP request through the middleware stack
func (k *Kernel) Handle(ctx context.Context, c *app.RequestContext, handler app.HandlerFunc) {
	// Create middleware chain
	var chain app.HandlerFunc = handler

	// Apply middleware in reverse order
	for i := len(k.middleware) - 1; i >= 0; i-- {
		middleware := k.middleware[i]
		chain = func(middleware app.HandlerFunc, next app.HandlerFunc) app.HandlerFunc {
			return func(ctx context.Context, c *app.RequestContext) {
				middleware(ctx, c)
				if !c.IsAborted() {
					next(ctx, c)
				}
			}
		}(middleware, chain)
	}

	// Execute the chain
	chain(ctx, c)
}
