package routing

import (
	"context"

	happ "github.com/cloudwego/hertz/pkg/app"
)

// Route represents a route registration
type Route struct {
	Method     string
	Path       string
	Handler    happ.HandlerFunc
	Middleware []happ.HandlerFunc
	RouteName  string
}

// RouterGroup represents a group of routes
type RouterGroup struct {
	prefix     string
	middleware []happ.HandlerFunc
	router     *Router
}

// Group creates a new route group
func (r *Router) Group(prefix string, middleware ...happ.HandlerFunc) *RouterGroup {
	return &RouterGroup{
		prefix:     prefix,
		middleware: middleware,
		router:     r,
	}
}

// Prefix returns the group prefix
func (rg *RouterGroup) Prefix() string {
	return rg.prefix
}

// Middleware returns the group middleware
func (rg *RouterGroup) Middleware() []happ.HandlerFunc {
	return rg.middleware
}

// combineMiddleware combines group middleware with route middleware
func (rg *RouterGroup) combineMiddleware(middleware []happ.HandlerFunc) []happ.HandlerFunc {
	result := make([]happ.HandlerFunc, len(rg.middleware)+len(middleware))
	copy(result, rg.middleware)
	copy(result[len(rg.middleware):], middleware)
	return result
}

// applyPrefix applies the group prefix to a path
func (rg *RouterGroup) applyPrefix(path string) string {
	if path == "/" {
		return rg.prefix
	}
	return rg.prefix + path
}

// GET registers a GET route
func (rg *RouterGroup) GET(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	combinedMiddleware := rg.combineMiddleware(middleware)
	fullPath := rg.applyPrefix(path)

	route := &Route{
		Method:     "GET",
		Path:       fullPath,
		Handler:    handler,
		Middleware: combinedMiddleware,
	}

	rg.router.registerRoute(route)
	return route
}

// POST registers a POST route
func (rg *RouterGroup) POST(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	combinedMiddleware := rg.combineMiddleware(middleware)
	fullPath := rg.applyPrefix(path)

	route := &Route{
		Method:     "POST",
		Path:       fullPath,
		Handler:    handler,
		Middleware: combinedMiddleware,
	}

	rg.router.registerRoute(route)
	return route
}

// PUT registers a PUT route
func (rg *RouterGroup) PUT(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	combinedMiddleware := rg.combineMiddleware(middleware)
	fullPath := rg.applyPrefix(path)

	route := &Route{
		Method:     "PUT",
		Path:       fullPath,
		Handler:    handler,
		Middleware: combinedMiddleware,
	}

	rg.router.registerRoute(route)
	return route
}

// DELETE registers a DELETE route
func (rg *RouterGroup) DELETE(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	combinedMiddleware := rg.combineMiddleware(middleware)
	fullPath := rg.applyPrefix(path)

	route := &Route{
		Method:     "DELETE",
		Path:       fullPath,
		Handler:    handler,
		Middleware: combinedMiddleware,
	}

	rg.router.registerRoute(route)
	return route
}

// PATCH registers a PATCH route
func (rg *RouterGroup) PATCH(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	combinedMiddleware := rg.combineMiddleware(middleware)
	fullPath := rg.applyPrefix(path)

	route := &Route{
		Method:     "PATCH",
		Path:       fullPath,
		Handler:    handler,
		Middleware: combinedMiddleware,
	}

	rg.router.registerRoute(route)
	return route
}

// OPTIONS registers an OPTIONS route
func (rg *RouterGroup) OPTIONS(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	combinedMiddleware := rg.combineMiddleware(middleware)
	fullPath := rg.applyPrefix(path)

	route := &Route{
		Method:     "OPTIONS",
		Path:       fullPath,
		Handler:    handler,
		Middleware: combinedMiddleware,
	}

	rg.router.registerRoute(route)
	return route
}

// HEAD registers a HEAD route
func (rg *RouterGroup) HEAD(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	combinedMiddleware := rg.combineMiddleware(middleware)
	fullPath := rg.applyPrefix(path)

	route := &Route{
		Method:     "HEAD",
		Path:       fullPath,
		Handler:    handler,
		Middleware: combinedMiddleware,
	}

	rg.router.registerRoute(route)
	return route
}

// Any registers a route for all HTTP methods
func (rg *RouterGroup) Any(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) []*Route {
	methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD"}
	routes := make([]*Route, len(methods))

	for i, method := range methods {
		routes[i] = rg.registerRouteWithMethod(method, path, handler, middleware...)
	}

	return routes
}

// registerRouteWithMethod registers a route with a specific method
func (rg *RouterGroup) registerRouteWithMethod(method, path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	combinedMiddleware := rg.combineMiddleware(middleware)
	fullPath := rg.applyPrefix(path)

	route := &Route{
		Method:     method,
		Path:       fullPath,
		Handler:    handler,
		Middleware: combinedMiddleware,
	}

	rg.router.registerRoute(route)
	return route
}

// Group creates a subgroup
func (rg *RouterGroup) Group(prefix string, middleware ...happ.HandlerFunc) *RouterGroup {
	// Combine parent and child middleware
	combinedMiddleware := rg.combineMiddleware(middleware)

	// Combine parent and child prefixes
	fullPrefix := rg.applyPrefix(prefix)

	return &RouterGroup{
		prefix:     fullPrefix,
		middleware: combinedMiddleware,
		router:     rg.router,
	}
}

// Name sets a name for the route
func (r *Route) Name(name string) *Route {
	r.RouteName = name
	return r
}

// registerRoute registers a route with the Hertz server
func (router *Router) registerRoute(route *Route) {
	// Create a handler that applies middleware
	handler := router.createMiddlewareChain(route.Middleware, route.Handler)

	// Register with the Hertz server based on method
	switch route.Method {
	case "GET":
		router.server.GET(route.Path, handler)
	case "POST":
		router.server.POST(route.Path, handler)
	case "PUT":
		router.server.PUT(route.Path, handler)
	case "DELETE":
		router.server.DELETE(route.Path, handler)
	case "PATCH":
		router.server.PATCH(route.Path, handler)
	case "OPTIONS":
		router.server.OPTIONS(route.Path, handler)
	case "HEAD":
		router.server.HEAD(route.Path, handler)
	}
}

// createMiddlewareChain creates a middleware chain
func (router *Router) createMiddlewareChain(middleware []happ.HandlerFunc, finalHandler happ.HandlerFunc) happ.HandlerFunc {
	if len(middleware) == 0 {
		return finalHandler
	}

	// Chain middleware in reverse order
	handler := finalHandler
	for i := len(middleware) - 1; i >= 0; i-- {
		mw := middleware[i]
		handler = func(next happ.HandlerFunc) happ.HandlerFunc {
			return func(ctx context.Context, c *happ.RequestContext) {
				mw(ctx, c)
				if !c.IsAborted() {
					next(ctx, c)
				}
			}
		}(handler)
	}

	return handler
}
