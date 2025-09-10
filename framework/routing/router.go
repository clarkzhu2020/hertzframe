package routing

import (
	"hertzframe/framework/http"

	happ "github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
)

// Router handles application routing
type Router struct {
	server     *server.Hertz
	httpKernel *http.Kernel
	routes     []*Route
}

// NewRouter creates a new router instance
func NewRouter(server *server.Hertz, httpKernel *http.Kernel) *Router {
	return &Router{
		server:     server,
		httpKernel: httpKernel,
		routes:     make([]*Route, 0),
	}
}

// GET registers a GET route
func (r *Router) GET(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	// Create a default group for root-level routes
	group := &RouterGroup{
		prefix:     "",
		middleware: []happ.HandlerFunc{},
		router:     r,
	}

	return group.GET(path, handler, middleware...)
}

// POST registers a POST route
func (r *Router) POST(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	// Create a default group for root-level routes
	group := &RouterGroup{
		prefix:     "",
		middleware: []happ.HandlerFunc{},
		router:     r,
	}

	return group.POST(path, handler, middleware...)
}

// PUT registers a PUT route
func (r *Router) PUT(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	// Create a default group for root-level routes
	group := &RouterGroup{
		prefix:     "",
		middleware: []happ.HandlerFunc{},
		router:     r,
	}

	return group.PUT(path, handler, middleware...)
}

// DELETE registers a DELETE route
func (r *Router) DELETE(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	// Create a default group for root-level routes
	group := &RouterGroup{
		prefix:     "",
		middleware: []happ.HandlerFunc{},
		router:     r,
	}

	return group.DELETE(path, handler, middleware...)
}

// PATCH registers a PATCH route
func (r *Router) PATCH(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	// Create a default group for root-level routes
	group := &RouterGroup{
		prefix:     "",
		middleware: []happ.HandlerFunc{},
		router:     r,
	}

	return group.PATCH(path, handler, middleware...)
}

// OPTIONS registers an OPTIONS route
func (r *Router) OPTIONS(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	// Create a default group for root-level routes
	group := &RouterGroup{
		prefix:     "",
		middleware: []happ.HandlerFunc{},
		router:     r,
	}

	return group.OPTIONS(path, handler, middleware...)
}

// HEAD registers a HEAD route
func (r *Router) HEAD(path string, handler happ.HandlerFunc, middleware ...happ.HandlerFunc) *Route {
	// Create a default group for root-level routes
	group := &RouterGroup{
		prefix:     "",
		middleware: []happ.HandlerFunc{},
		router:     r,
	}

	return group.HEAD(path, handler, middleware...)
}

// LoadWebRoutes loads web routes from the routes directory
func (r *Router) LoadWebRoutes(registerFunc func(*Router)) {
	// Load routes from routes/web.go
	registerFunc(r)
}

// LoadAPIRoutes loads API routes from the routes directory
func (r *Router) LoadAPIRoutes() {
	// Load routes from routes/api.go (if exists)
	// This can be implemented when API routes are needed
}
