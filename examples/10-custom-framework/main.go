package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// =====================================================
// Custom Middleware Framework Implementation
// =====================================================

// Context wraps http.Request with additional functionality
type Context struct {
	Request  *http.Request
	Response http.ResponseWriter
	Params   map[string]string
	Data     map[string]interface{}
	handlers []HandlerFunc
	index    int
}

// HandlerFunc is the signature for middleware and handlers
type HandlerFunc func(*Context)

// NewContext creates a new context
func NewContext(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		Request:  r,
		Response: w,
		Params:   make(map[string]string),
		Data:     make(map[string]interface{}),
		index:    -1,
	}
}

// Next calls the next middleware in the chain
func (c *Context) Next() {
	c.index++
	for c.index < len(c.handlers) {
		c.handlers[c.index](c)
		c.index++
	}
}

// JSON sends a JSON response
func (c *Context) JSON(code int, obj interface{}) {
	c.Response.Header().Set("Content-Type", "application/json")
	c.Response.WriteHeader(code)
	json.NewEncoder(c.Response).Encode(obj)
}

// String sends a plain text response
func (c *Context) String(code int, format string, values ...interface{}) {
	c.Response.Header().Set("Content-Type", "text/plain")
	c.Response.WriteHeader(code)
	fmt.Fprintf(c.Response, format, values...)
}

// HTML sends an HTML response
func (c *Context) HTML(code int, html string) {
	c.Response.Header().Set("Content-Type", "text/html")
	c.Response.WriteHeader(code)
	fmt.Fprint(c.Response, html)
}

// Error sends an error response
func (c *Context) Error(code int, message string) {
	c.JSON(code, map[string]string{"error": message})
}

// Get retrieves data from context
func (c *Context) Get(key string) (interface{}, bool) {
	val, exists := c.Data[key]
	return val, exists
}

// Set stores data in context
func (c *Context) Set(key string, value interface{}) {
	c.Data[key] = value
}

// Query gets query parameter
func (c *Context) Query(key string) string {
	return c.Request.URL.Query().Get(key)
}

// PostForm gets form parameter
func (c *Context) PostForm(key string) string {
	return c.Request.FormValue(key)
}

// GetHeader gets request header
func (c *Context) GetHeader(key string) string {
	return c.Request.Header.Get(key)
}

// SetHeader sets response header
func (c *Context) SetHeader(key, value string) {
	c.Response.Header().Set(key, value)
}

// =====================================================
// Framework Engine
// =====================================================

// Engine is the core of our framework
type Engine struct {
	router      *Router
	middlewares []HandlerFunc
}

// New creates a new Engine
func New() *Engine {
	return &Engine{
		router: NewRouter(),
	}
}

// Use adds global middleware
func (e *Engine) Use(middleware HandlerFunc) {
	e.middlewares = append(e.middlewares, middleware)
}

// GET registers a GET route
func (e *Engine) GET(path string, handlers ...HandlerFunc) {
	e.router.AddRoute("GET", path, handlers)
}

// POST registers a POST route
func (e *Engine) POST(path string, handlers ...HandlerFunc) {
	e.router.AddRoute("POST", path, handlers)
}

// PUT registers a PUT route
func (e *Engine) PUT(path string, handlers ...HandlerFunc) {
	e.router.AddRoute("PUT", path, handlers)
}

// DELETE registers a DELETE route
func (e *Engine) DELETE(path string, handlers ...HandlerFunc) {
	e.router.AddRoute("DELETE", path, handlers)
}

// ServeHTTP implements http.Handler interface
func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := NewContext(w, r)

	// Add global middlewares
	ctx.handlers = append(ctx.handlers, e.middlewares...)

	// Find route and add route handlers
	handlers, params := e.router.Match(r.Method, r.URL.Path)
	ctx.Params = params
	ctx.handlers = append(ctx.handlers, handlers...)

	// Start middleware chain
	ctx.Next()
}

// Run starts the HTTP server
func (e *Engine) Run(addr string) error {
	log.Printf("Server starting on %s", addr)
	return http.ListenAndServe(addr, e)
}

// =====================================================
// Simple Router
// =====================================================

// Router handles route matching
type Router struct {
	routes map[string]map[string][]HandlerFunc
}

// NewRouter creates a new router
func NewRouter() *Router {
	return &Router{
		routes: make(map[string]map[string][]HandlerFunc),
	}
}

// AddRoute adds a route
func (r *Router) AddRoute(method, path string, handlers []HandlerFunc) {
	if r.routes[method] == nil {
		r.routes[method] = make(map[string][]HandlerFunc)
	}
	r.routes[method][path] = handlers
}

// Match finds handlers for a route
func (r *Router) Match(method, path string) ([]HandlerFunc, map[string]string) {
	if methodRoutes, exists := r.routes[method]; exists {
		if handlers, exists := methodRoutes[path]; exists {
			return handlers, nil
		}
	}

	// Return 404 handler
	return []HandlerFunc{func(c *Context) {
		c.Error(http.StatusNotFound, "Route not found")
	}}, nil
}

// =====================================================
// Example Middleware
// =====================================================

// Logger middleware
func Logger() HandlerFunc {
	return func(c *Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		log.Printf("[Logger] Started %s %s", method, path)

		c.Next()

		duration := time.Since(start)
		log.Printf("[Logger] Completed %s %s in %v", method, path, duration)
	}
}

// Recovery middleware
func Recovery() HandlerFunc {
	return func(c *Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[Recovery] Panic recovered: %v", err)
				c.Error(http.StatusInternalServerError, "Internal server error")
			}
		}()

		c.Next()
	}
}

// Auth middleware
func Auth() HandlerFunc {
	return func(c *Context) {
		token := c.GetHeader("Authorization")

		if token == "" {
			c.Error(http.StatusUnauthorized, "Missing authorization token")
			return
		}

		if !strings.HasPrefix(token, "Bearer ") {
			c.Error(http.StatusUnauthorized, "Invalid authorization format")
			return
		}

		// Validate token (simplified)
		tokenValue := strings.TrimPrefix(token, "Bearer ")
		if tokenValue != "secret123" {
			c.Error(http.StatusUnauthorized, "Invalid token")
			return
		}

		// Store user info in context
		c.Set("user", map[string]string{
			"id":   "123",
			"name": "John Doe",
		})

		c.Next()
	}
}

// RequestID middleware
func RequestID() HandlerFunc {
	return func(c *Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("%d", time.Now().UnixNano())
		}

		c.SetHeader("X-Request-ID", requestID)
		c.Set("request_id", requestID)

		c.Next()
	}
}

// CORS middleware
func CORS() HandlerFunc {
	return func(c *Context) {
		c.SetHeader("Access-Control-Allow-Origin", "*")
		c.SetHeader("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.SetHeader("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.Response.WriteHeader(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// =====================================================
// Example Handlers
// =====================================================

func main() {
	// Create framework instance
	app := New()

	// Global middleware
	app.Use(Recovery())
	app.Use(Logger())
	app.Use(RequestID())
	app.Use(CORS())

	// Public routes
	app.GET("/", func(c *Context) {
		c.HTML(http.StatusOK, `
		<h1>Custom Middleware Framework</h1>
		<p>A simple framework built from scratch demonstrating middleware patterns!</p>
		<h2>Try these endpoints:</h2>
		<ul>
			<li>GET / - This page</li>
			<li>GET /api/public - Public API</li>
			<li>GET /api/user - Protected API (requires auth)</li>
			<li>POST /api/data - Post data</li>
			<li>GET /panic - Test recovery middleware</li>
		</ul>
		`)
	})

	app.GET("/api/public", func(c *Context) {
		c.JSON(http.StatusOK, map[string]interface{}{
			"message":   "Public endpoint",
			"timestamp": time.Now(),
		})
	})

	// Protected routes (with Auth middleware)
	app.GET("/api/user", Auth(), func(c *Context) {
		user, _ := c.Get("user")
		c.JSON(http.StatusOK, map[string]interface{}{
			"message": "Protected endpoint",
			"user":    user,
		})
	})

	app.POST("/api/data", func(c *Context) {
		name := c.PostForm("name")
		if name == "" {
			c.Error(http.StatusBadRequest, "Name is required")
			return
		}

		c.JSON(http.StatusCreated, map[string]interface{}{
			"message": "Data created",
			"name":    name,
		})
	})

	app.GET("/panic", func(c *Context) {
		panic("Testing panic recovery!")
	})

	// Query parameters example
	app.GET("/search", func(c *Context) {
		query := c.Query("q")
		if query == "" {
			c.Error(http.StatusBadRequest, "Query parameter 'q' is required")
			return
		}

		c.JSON(http.StatusOK, map[string]interface{}{
			"query":   query,
			"results": []string{"result1", "result2", "result3"},
		})
	})

	// Start server
	log.Println("\nCustom Middleware Framework")
	log.Println("===========================")
	log.Println("\nFeatures:")
	log.Println("  ✓ Middleware chaining")
	log.Println("  ✓ Context with data storage")
	log.Println("  ✓ Route handling (GET, POST, PUT, DELETE)")
	log.Println("  ✓ JSON/HTML/Text responses")
	log.Println("  ✓ Recovery, Logging, Auth, CORS, RequestID")
	log.Println("\nTry these commands:")
	log.Println("  curl http://localhost:8080/")
	log.Println("  curl http://localhost:8080/api/public")
	log.Println("  curl -H 'Authorization: Bearer secret123' http://localhost:8080/api/user")
	log.Println("  curl http://localhost:8080/panic")
	log.Println("  curl http://localhost:8080/search?q=golang")

	log.Fatal(app.Run(":8080"))
}
