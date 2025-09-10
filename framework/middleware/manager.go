package middleware

import (
	"context"

	happ "github.com/cloudwego/hertz/pkg/app"
)

// Middleware represents a middleware function
type Middleware interface {
	Handle(ctx context.Context, c *happ.RequestContext, next func(ctx context.Context, c *happ.RequestContext))
}

// Func is a function that implements the Middleware interface
type Func func(ctx context.Context, c *happ.RequestContext, next func(ctx context.Context, c *happ.RequestContext))

// Handle implements the Middleware interface for Func
func (f Func) Handle(ctx context.Context, c *happ.RequestContext, next func(ctx context.Context, c *happ.RequestContext)) {
	f(ctx, c, next)
}

// Manager handles middleware registration and execution
type Manager struct {
	middlewares map[string]Middleware
}

// NewManager creates a new middleware manager
func NewManager() *Manager {
	return &Manager{
		middlewares: make(map[string]Middleware),
	}
}

// Register registers a middleware with a name
func (m *Manager) Register(name string, middleware Middleware) {
	m.middlewares[name] = middleware
}

// Get retrieves a middleware by name
func (m *Manager) Get(name string) Middleware {
	return m.middlewares[name]
}

// GetAll retrieves all registered middlewares
func (m *Manager) GetAll() map[string]Middleware {
	return m.middlewares
}

// ConvertToHertzMiddleware converts a Middleware to Hertz's HandlerFunc
func ConvertToHertzMiddleware(middleware Middleware) happ.HandlerFunc {
	return func(ctx context.Context, c *happ.RequestContext) {
		middleware.Handle(ctx, c, func(ctx context.Context, c *happ.RequestContext) {
			c.Next(ctx)
		})
	}
}

// ConvertToHertzMiddlewares converts multiple Middlewares to Hertz's HandlerFuncs
func ConvertToHertzMiddlewares(middlewares ...Middleware) []happ.HandlerFunc {
	result := make([]happ.HandlerFunc, len(middlewares))
	for i, middleware := range middlewares {
		result[i] = ConvertToHertzMiddleware(middleware)
	}
	return result
}

// Chain creates a middleware chain from multiple middlewares
func Chain(middlewares ...Middleware) happ.HandlerFunc {
	if len(middlewares) == 0 {
		return func(ctx context.Context, c *happ.RequestContext) {
			c.Next(ctx)
		}
	}

	return func(ctx context.Context, c *happ.RequestContext) {
		// Create the chain by reversing the order
		handler := func(ctx context.Context, c *happ.RequestContext) {
			c.Next(ctx)
		}

		for i := len(middlewares) - 1; i >= 0; i-- {
			middleware := middlewares[i]
			next := handler
			handler = func(m Middleware, next happ.HandlerFunc) happ.HandlerFunc {
				return func(ctx context.Context, c *happ.RequestContext) {
					m.Handle(ctx, c, func(ctx context.Context, c *happ.RequestContext) {
						next(ctx, c)
					})
				}
			}(middleware, next)
		}

		handler(ctx, c)
	}
}
