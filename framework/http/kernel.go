package http

import (
	"context"
	"hertzframe/framework/middleware"

	"github.com/cloudwego/hertz/pkg/app"
)

// Kernel handles HTTP requests and middleware
type Kernel struct {
	middleware        []app.HandlerFunc
	middlewareManager *middleware.Manager
	globalMiddleware  []string
	routeMiddleware   map[string]app.HandlerFunc
}

// NewKernel creates a new HTTP kernel
func NewKernel() *Kernel {
	return &Kernel{
		middleware:        make([]app.HandlerFunc, 0),
		middlewareManager: middleware.NewManager(),
		globalMiddleware:  make([]string, 0),
		routeMiddleware:   make(map[string]app.HandlerFunc),
	}
}

// RegisterGlobalMiddleware registers global middleware by name
func (k *Kernel) RegisterGlobalMiddleware(name string) {
	k.globalMiddleware = append(k.globalMiddleware, name)
}

// RegisterRouteMiddleware registers route-specific middleware
func (k *Kernel) RegisterRouteMiddleware(name string, middleware app.HandlerFunc) {
	k.routeMiddleware[name] = middleware
}

// RegisterMiddleware registers middleware with the manager
func (k *Kernel) RegisterMiddleware(name string, middleware middleware.Middleware) {
	k.middlewareManager.Register(name, middleware)
}

// AddMiddleware adds middleware to the kernel
func (k *Kernel) AddMiddleware(middleware ...app.HandlerFunc) {
	k.middleware = append(k.middleware, middleware...)
}

// GetMiddleware returns all registered middleware
func (k *Kernel) GetMiddleware() []app.HandlerFunc {
	return k.middleware
}

// GetMiddlewareManager returns the middleware manager
func (k *Kernel) GetMiddlewareManager() *middleware.Manager {
	return k.middlewareManager
}

// BuildGlobalMiddleware builds the global middleware chain
func (k *Kernel) BuildGlobalMiddleware() []app.HandlerFunc {
	globalMw := make([]app.HandlerFunc, 0)

	// Convert named global middleware to handler functions
	for _, name := range k.globalMiddleware {
		if mw := k.middlewareManager.Get(name); mw != nil {
			globalMw = append(globalMw, middleware.ConvertToHertzMiddleware(mw))
		}
	}

	// Add any additional middleware
	globalMw = append(globalMw, k.middleware...)

	return globalMw
}

// GetRouteMiddleware returns route middleware by name
func (k *Kernel) GetRouteMiddleware(name string) app.HandlerFunc {
	return k.routeMiddleware[name]
}

// Handle processes an HTTP request through the middleware stack
func (k *Kernel) Handle(ctx context.Context, c *app.RequestContext, handler app.HandlerFunc) {
	// Get global middleware
	globalMw := k.BuildGlobalMiddleware()

	// Create middleware chain
	var chain app.HandlerFunc = handler

	// Apply middleware in reverse order
	for i := len(globalMw) - 1; i >= 0; i-- {
		middleware := globalMw[i]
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
