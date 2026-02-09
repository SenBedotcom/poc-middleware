# Middleware Concepts

A deep dive into middleware concepts, patterns, and how they work under the hood.

## Table of Contents

1. [What is Middleware?](#what-is-middleware)
2. [The Handler Pattern](#the-handler-pattern)
3. [How Middleware Works](#how-middleware-works)
4. [Execution Flow](#execution-flow)
5. [Context and Data Passing](#context-and-data-passing)
6. [Common Patterns](#common-patterns)

---

## What is Middleware?

Middleware is a software design pattern that allows you to execute code before and after your main request handler. Think of it as a series of checkpoints that a request must pass through.

### Real-World Analogies

**Airport Security:**
```
You → Security Check → Passport Control → Customs → Gate → Airplane
```

Each checkpoint (middleware) can:
- Inspect your documents (request)
- Add stamps (modify request/response)
- Reject you (stop the chain)
- Let you through (call next)

**Restaurant:**
```
Guest → Host (check reservation) → Waiter (take order) → Chef (prepare food) → Waiter (serve) → Guest
```

### Web Application Middleware

```
Request → Logger → Auth → CORS → Rate Limit → Handler → Response
```

---

## The Handler Pattern

Go's standard library uses the `http.Handler` interface for middleware:

```go
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}
```

### Basic Handler

```go
func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello, World!")
}
```

### Handler Function Type

```go
type HandlerFunc func(ResponseWriter, *Request)

// HandlerFunc implements Handler interface
func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) {
    f(w, r)
}
```

This allows functions to be used as handlers:

```go
http.HandleFunc("/hello", helloHandler)
// Equivalent to:
http.Handle("/hello", http.HandlerFunc(helloHandler))
```

---

## How Middleware Works

### The Wrapper Pattern

Middleware wraps handlers like Russian nesting dolls:

```
┌─────────────────────────────────────┐
│ Logger Middleware                   │
│  ┌───────────────────────────────┐  │
│  │ Auth Middleware               │  │
│  │  ┌─────────────────────────┐  │  │
│  │  │ Handler                 │  │  │
│  │  └─────────────────────────┘  │  │
│  └───────────────────────────────┘  │
└─────────────────────────────────────┘
```

### Middleware Signature

```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Code BEFORE handler
        
        next.ServeHTTP(w, r)
        
        // Code AFTER handler
    })
}
```

### Step-by-Step Breakdown

```go
func loggingMiddleware(next http.Handler) http.Handler {
    // 1. This function takes a handler and returns a new handler
    
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 2. This is the actual middleware logic
        
        // Execute BEFORE the next handler
        log.Printf("Request: %s %s", r.Method, r.URL.Path)
        
        // 3. Call the next handler in the chain
        next.ServeHTTP(w, r)
        
        // Execute AFTER the next handler
        log.Printf("Response sent")
    })
}
```

### Applying Middleware

```go
// Create handler
handler := http.HandlerFunc(helloHandler)

// Wrap with middleware
wrappedHandler := loggingMiddleware(handler)

// Start server
http.ListenAndServe(":8080", wrappedHandler)
```

---

## Execution Flow

### Request Flow (FIFO)

Middleware executes in **First In, First Out** order on the way to the handler:

```go
func middleware1(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Println("M1: Before")
        next.ServeHTTP(w, r)
        fmt.Println("M1: After")
    })
}

func middleware2(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Println("M2: Before")
        next.ServeHTTP(w, r)
        fmt.Println("M2: After")
    })
}

handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    fmt.Println("Handler")
    fmt.Fprintf(w, "Done")
})

// Chain: middleware1 -> middleware2 -> handler
wrapped := middleware1(middleware2(handler))
```

**Output:**
```
M1: Before
M2: Before
Handler
M2: After
M1: After
```

### Visual Flow Diagram

```
Request
  ↓
┌────────────────────┐
│ Middleware 1       │
│  • Log request     │ ← Before
│  • Start timer     │
└────────────────────┘
  ↓
┌────────────────────┐
│ Middleware 2       │
│  • Check auth      │ ← Before
└────────────────────┘
  ↓
┌────────────────────┐
│ Handler            │
│  • Business logic  │
└────────────────────┘
  ↓
┌────────────────────┐
│ Middleware 2       │
│  • Add headers     │ ← After
└────────────────────┘
  ↓
┌────────────────────┐
│ Middleware 1       │
│  • Log duration    │ ← After
└────────────────────┘
  ↓
Response
```

### Response Flow (LIFO)

Code after `next.ServeHTTP()` executes in **Last In, First Out** order:

```
Handler executes first
  ↓
Middleware 2 "after" code executes
  ↓
Middleware 1 "after" code executes
```

This is like unwinding a stack.

---

## Context and Data Passing

### Why Context?

Context allows middleware to pass data to handlers and other middleware without using global variables.

### Using Context

```go
type contextKey string

const userKey contextKey = "user"

// Store in context
func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        user := &User{ID: "123", Name: "John"}
        
        // Add to context
        ctx := context.WithValue(r.Context(), userKey, user)
        
        // Pass modified request with new context
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Retrieve from context
func handler(w http.ResponseWriter, r *http.Request) {
    // Get from context
    user, ok := r.Context().Value(userKey).(*User)
    if !ok {
        http.Error(w, "No user in context", http.StatusInternalServerError)
        return
    }
    
    fmt.Fprintf(w, "Hello, %s!", user.Name)
}
```

### Context Best Practices

**Use Custom Types for Keys:**
```go
// Good: Custom type prevents collisions
type contextKey string
const userKey contextKey = "user"

// Bad: String keys can collide
const userKey = "user"
```

**Type Assertions:**
```go
// Always check type assertion
user, ok := r.Context().Value(userKey).(*User)
if !ok {
    // Handle missing or wrong type
}
```

**Context Values Should Be:**
- Request-scoped
- Immutable
- Safe for concurrent access

---

## Common Patterns

### 1. Early Termination

Stop the chain if validation fails:

```go
func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        
        if token == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return // Don't call next.ServeHTTP()
        }
        
        next.ServeHTTP(w, r)
    })
}
```

### 2. Conditional Middleware

Apply middleware only when needed:

```go
func conditionalMiddleware(condition bool, mw func(http.Handler) http.Handler) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        if condition {
            return mw(next)
        }
        return next
    }
}

// Usage
handler := conditionalMiddleware(isDevelopment, debugMiddleware)(myHandler)
```

### 3. Middleware Factory

Create configurable middleware:

```go
func rateLimitMiddleware(requestsPerMinute int) func(http.Handler) http.Handler {
    limiter := NewRateLimiter(requestsPerMinute)
    
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if !limiter.Allow() {
                http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

// Usage
handler := rateLimitMiddleware(100)(myHandler)
```

### 4. Chaining Helper

Helper function to chain multiple middleware:

```go
func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
    // Apply in reverse order
    for i := len(middlewares) - 1; i >= 0; i-- {
        handler = middlewares[i](handler)
    }
    return handler
}

// Usage
handler := chain(
    myHandler,
    loggingMiddleware,
    authMiddleware,
    rateLimitMiddleware(100),
)
```

### 5. Response Writer Wrapper

Capture response details:

```go
type responseWriter struct {
    http.ResponseWriter
    statusCode int
    bytesWritten int
}

func (rw *responseWriter) WriteHeader(statusCode int) {
    rw.statusCode = statusCode
    rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
    n, err := rw.ResponseWriter.Write(b)
    rw.bytesWritten += n
    return n, err
}

func metricsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
        
        next.ServeHTTP(rw, r)
        
        // Log metrics
        log.Printf("Status: %d, Bytes: %d", rw.statusCode, rw.bytesWritten)
    })
}
```

---

## Advanced Concepts

### Middleware Composition

Combine multiple middleware into one:

```go
func securityMiddleware() func(http.Handler) http.Handler {
    return chain(
        corsMiddleware(),
        csrfMiddleware(),
        rateLimitMiddleware(100),
    )
}

// Usage
handler := securityMiddleware()(myHandler)
```

### Per-Route Middleware

Different middleware for different routes:

```go
mux := http.NewServeMux()

// Public routes
mux.Handle("/public", publicHandler)

// Protected routes
mux.Handle("/admin", chain(
    adminHandler,
    authMiddleware,
    adminRoleMiddleware,
))
```

### Middleware Groups

Group related middleware:

```go
type MiddlewareGroup struct {
    middlewares []func(http.Handler) http.Handler
}

func (mg *MiddlewareGroup) Use(mw func(http.Handler) http.Handler) {
    mg.middlewares = append(mg.middlewares, mw)
}

func (mg *MiddlewareGroup) Apply(handler http.Handler) http.Handler {
    return chain(handler, mg.middlewares...)
}

// Usage
apiGroup := &MiddlewareGroup{}
apiGroup.Use(loggingMiddleware)
apiGroup.Use(authMiddleware)
apiGroup.Use(rateLimitMiddleware(100))

handler := apiGroup.Apply(myHandler)
```

---

## Summary

### Key Concepts

1. **Middleware wraps handlers** - Like Russian dolls
2. **Request flows through middleware** - FIFO order
3. **Response flows back** - LIFO order
4. **Context passes data** - Request-scoped, thread-safe
5. **Early termination** - Don't call next if validation fails
6. **Chainable** - Combine multiple middleware easily

### Mental Model

Think of middleware as:
- **Layers** - Each layer adds functionality
- **Pipeline** - Request flows through each stage
- **Decorators** - Enhance behavior without changing core logic
- **Filters** - Can stop or modify requests/responses

### Next Steps

- Read [Best Practices](./best-practices.md) for production tips
- See [Examples](../examples/) for practical implementations
- Compare [Frameworks](./comparison.md) to see different approaches
