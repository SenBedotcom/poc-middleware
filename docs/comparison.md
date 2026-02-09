# Go Web Framework Comparison

Comparison of popular Go web frameworks and their middleware implementations.

## Table of Contents

1. [Framework Overview](#framework-overview)
2. [Standard Library (net/http)](#standard-library-nethttp)
3. [Gin](#gin)
4. [Echo](#echo)
5. [Chi](#chi)
6. [Fiber](#fiber)
7. [Feature Comparison](#feature-comparison)
8. [Which to Choose?](#which-to-choose)

---

## Framework Overview

| Framework | Stars* | Focus | Middleware Style | Performance |
|-----------|--------|-------|------------------|-------------|
| net/http | stdlib | Simplicity | Handler wrapping | Good |
| Gin | ~75k | Speed | Context-based | Excellent |
| Echo | ~29k | Performance | Context-based | Excellent |
| Chi | ~17k | Simplicity | Handler wrapping | Good |
| Fiber | ~32k | Express.js-like | Context-based | Excellent |

\*GitHub stars (approximate, as of 2024)

---

## Standard Library (net/http)

The foundation that all frameworks build upon.

### Middleware Pattern

```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Before handler
        next.ServeHTTP(w, r)
        // After handler
    })
}
```

### Example

```go
package main

import (
    "fmt"
    "log"
    "net/http"
)

func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello, World!")
}

func main() {
    mux := http.NewServeMux()
    mux.Handle("/", loggingMiddleware(http.HandlerFunc(helloHandler)))
    
    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

### Pros
- ✅ No external dependencies
- ✅ Full control
- ✅ Well documented
- ✅ Stable API

### Cons
- ❌ More boilerplate
- ❌ No routing features (need third-party)
- ❌ Manual middleware chaining

---

## Gin

Fast, minimalist web framework with excellent performance.

**GitHub:** https://github.com/gin-gonic/gin

### Middleware Pattern

```go
func middleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Before handler
        c.Next()
        // After handler
    }
}
```

### Example

```go
package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

func loggingMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        log.Printf("%s %s", c.Request.Method, c.Request.URL.Path)
        c.Next()
    }
}

func authMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
            c.Abort() // Stop the chain
            return
        }
        
        c.Set("user", "john_doe") // Store in context
        c.Next()
    }
}

func main() {
    r := gin.Default() // Includes Logger and Recovery middleware
    
    // Global middleware
    r.Use(loggingMiddleware())
    
    // Route-specific middleware
    r.GET("/public", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"message": "public"})
    })
    
    r.GET("/protected", authMiddleware(), func(c *gin.Context) {
        user := c.GetString("user")
        c.JSON(http.StatusOK, gin.H{"message": "protected", "user": user})
    })
    
    r.Run(":8080")
}
```

### Key Features

- **Context-based**: Rich context object with helpers
- **JSON validation**: Built-in request validation
- **Routing**: Path parameters, query params, URL params
- **Performance**: One of the fastest Go frameworks

### Context Methods

```go
c.JSON(200, data)              // Send JSON response
c.Param("id")                  // Get URL parameter
c.Query("page")                // Get query parameter
c.PostForm("name")             // Get form data
c.Set("key", value)            // Store in context
c.Get("key")                   // Retrieve from context
c.Abort()                      // Stop middleware chain
c.Next()                       // Continue to next middleware
```

### Pros
- ✅ Very fast
- ✅ Great documentation
- ✅ Rich ecosystem
- ✅ Built-in validation

### Cons
- ❌ Custom context (not standard context.Context)
- ❌ Opinionated structure

---

## Echo

High performance, extensible web framework.

**GitHub:** https://github.com/labstack/echo

### Middleware Pattern

```go
func middleware(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        // Before handler
        err := next(c)
        // After handler
        return err
    }
}
```

### Example

```go
package main

import (
    "net/http"
    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"
)

func loggingMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        log.Printf("%s %s", c.Request().Method, c.Request().URL.Path)
        return next(c)
    }
}

func authMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        token := c.Request().Header.Get("Authorization")
        if token == "" {
            return c.JSON(http.StatusUnauthorized, map[string]string{
                "error": "Unauthorized",
            })
        }
        
        c.Set("user", "john_doe")
        return next(c)
    }
}

func main() {
    e := echo.New()
    
    // Global middleware
    e.Use(middleware.Logger())
    e.Use(middleware.Recover())
    e.Use(loggingMiddleware)
    
    // Routes
    e.GET("/public", func(c echo.Context) error {
        return c.JSON(http.StatusOK, map[string]string{"message": "public"})
    })
    
    // Route group with middleware
    protected := e.Group("/protected")
    protected.Use(authMiddleware)
    protected.GET("/resource", func(c echo.Context) error {
        user := c.Get("user").(string)
        return c.JSON(http.StatusOK, map[string]string{
            "message": "protected",
            "user": user,
        })
    })
    
    e.Start(":8080")
}
```

### Key Features

- **Error handling**: Centralized error handling
- **Middleware**: Extensive built-in middleware
- **Route groups**: Easy to organize routes
- **Binding**: Request data binding

### Context Methods

```go
c.JSON(200, data)              // Send JSON response
c.Param("id")                  // Get URL parameter
c.QueryParam("page")           // Get query parameter
c.FormValue("name")            // Get form data
c.Set("key", value)            // Store in context
c.Get("key")                   // Retrieve from context
c.Bind(&struct)                // Bind request data
```

### Pros
- ✅ Excellent performance
- ✅ Rich middleware ecosystem
- ✅ Good documentation
- ✅ Error handling

### Cons
- ❌ Custom context type
- ❌ Learning curve for error handling

---

## Chi

Lightweight, idiomatic router based on standard library.

**GitHub:** https://github.com/go-chi/chi

### Middleware Pattern

```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Before handler
        next.ServeHTTP(w, r)
        // After handler
    })
}
```

### Example

```go
package main

import (
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
)

func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if token == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        ctx := context.WithValue(r.Context(), "user", "john_doe")
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func main() {
    r := chi.NewRouter()
    
    // Global middleware
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)
    r.Use(loggingMiddleware)
    
    // Public route
    r.Get("/public", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("public"))
    })
    
    // Protected routes group
    r.Group(func(r chi.Router) {
        r.Use(authMiddleware)
        
        r.Get("/protected", func(w http.ResponseWriter, r *http.Request) {
            user := r.Context().Value("user").(string)
            w.Write([]byte("protected: " + user))
        })
    })
    
    http.ListenAndServe(":8080", r)
}
```

### Key Features

- **Standard library compatible**: Uses `http.Handler`
- **Routing**: URL parameters, sub-routers
- **Middleware**: Compatible with any `net/http` middleware
- **Minimalist**: Small, focused API

### Pros
- ✅ Uses standard library types
- ✅ Lightweight
- ✅ Easy to learn
- ✅ Compatible with existing middleware

### Cons
- ❌ No built-in context helpers
- ❌ Manual response handling

---

## Fiber

Express.js-inspired framework built on Fasthttp.

**GitHub:** https://github.com/gofiber/fiber

### Middleware Pattern

```go
func middleware(c *fiber.Ctx) error {
    // Before handler
    err := c.Next()
    // After handler
    return err
}
```

### Example

```go
package main

import (
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/logger"
    "github.com/gofiber/fiber/v2/middleware/recover"
)

func loggingMiddleware(c *fiber.Ctx) error {
    log.Printf("%s %s", c.Method(), c.Path())
    return c.Next()
}

func authMiddleware(c *fiber.Ctx) error {
    token := c.Get("Authorization")
    if token == "" {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "error": "Unauthorized",
        })
    }
    
    c.Locals("user", "john_doe")
    return c.Next()
}

func main() {
    app := fiber.New()
    
    // Global middleware
    app.Use(logger.New())
    app.Use(recover.New())
    app.Use(loggingMiddleware)
    
    // Routes
    app.Get("/public", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{"message": "public"})
    })
    
    // Protected routes
    protected := app.Group("/protected")
    protected.Use(authMiddleware)
    protected.Get("/resource", func(c *fiber.Ctx) error {
        user := c.Locals("user").(string)
        return c.JSON(fiber.Map{
            "message": "protected",
            "user": user,
        })
    })
    
    app.Listen(":8080")
}
```

### Key Features

- **Express.js-like API**: Familiar to JavaScript developers
- **Very fast**: Built on Fasthttp
- **Rich features**: Template engines, static files, WebSockets
- **Low memory**: Efficient memory usage

### Context Methods

```go
c.JSON(data)                   // Send JSON response
c.Params("id")                 // Get URL parameter
c.Query("page")                // Get query parameter
c.FormValue("name")            // Get form data
c.Locals("key", value)         // Store in context
c.Locals("key")                // Retrieve from context
c.Next()                       // Continue to next middleware
```

### Pros
- ✅ Extremely fast
- ✅ Express.js-like API
- ✅ Low memory usage
- ✅ Rich feature set

### Cons
- ❌ Not based on net/http (uses fasthttp)
- ❌ Incompatible with standard middleware
- ❌ Less ecosystem support

---

## Feature Comparison

| Feature | net/http | Gin | Echo | Chi | Fiber |
|---------|----------|-----|------|-----|-------|
| **Standard lib** | ✅ | ❌ | ❌ | ✅ | ❌ |
| **Performance** | Good | Excellent | Excellent | Good | Excellent |
| **JSON helpers** | ❌ | ✅ | ✅ | ❌ | ✅ |
| **Validation** | ❌ | ✅ | ✅ | ❌ | ✅ |
| **Route params** | ❌ | ✅ | ✅ | ✅ | ✅ |
| **Route groups** | ❌ | ✅ | ✅ | ✅ | ✅ |
| **Context helpers** | ❌ | ✅ | ✅ | ❌ | ✅ |
| **Learning curve** | Easy | Easy | Medium | Easy | Easy |
| **Ecosystem** | Large | Large | Medium | Medium | Growing |

---

## Which to Choose?

### Use **net/http** if:
- You want no dependencies
- You're building a simple API
- You prefer full control
- You're learning Go web development

### Use **Gin** if:
- You need high performance
- You want JSON validation
- You want good documentation
- You need a mature ecosystem

### Use **Echo** if:
- You want performance + features
- You like centralized error handling
- You need middleware groups
- You want built-in middleware

### Use **Chi** if:
- You want standard library compatibility
- You prefer minimal abstraction
- You have existing net/http middleware
- You like idiomatic Go

### Use **Fiber** if:
- You come from Express.js background
- You need extreme performance
- Memory efficiency is critical
- You don't need net/http compatibility

---

## Migration Examples

### From net/http to Gin

**Before (net/http):**
```go
func handler(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(map[string]string{"message": "hello"})
}
```

**After (Gin):**
```go
func handler(c *gin.Context) {
    c.JSON(200, gin.H{"message": "hello"})
}
```

### From Express.js to Fiber

**Express.js:**
```javascript
app.get('/user/:id', (req, res) => {
    res.json({ id: req.params.id })
})
```

**Fiber:**
```go
app.Get("/user/:id", func(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{"id": c.Params("id")})
})
```

---

## Summary

- **net/http**: Best for learning, no dependencies
- **Gin**: Best all-around choice for most projects
- **Echo**: Great for feature-rich applications
- **Chi**: Best for standard library fans
- **Fiber**: Best for extreme performance needs

All frameworks support middleware well, choose based on your project needs and team preferences.
