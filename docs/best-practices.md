# Middleware Best Practices

This document covers best practices, common pitfalls, and recommendations for using middleware effectively.

## Table of Contents

1. [General Principles](#general-principles)
2. [Middleware Ordering](#middleware-ordering)
3. [Performance Considerations](#performance-considerations)
4. [Error Handling](#error-handling)
5. [Testing Strategies](#testing-strategies)
6. [Common Pitfalls](#common-pitfalls)
7. [When to Use Middleware](#when-to-use-middleware)

---

## General Principles

### Keep Middleware Focused

Each middleware should have a single, well-defined responsibility:

**Good:**
```go
func loggingMiddleware(next http.Handler) http.Handler {
    // Only handles logging
}

func authMiddleware(next http.Handler) http.Handler {
    // Only handles authentication
}
```

**Bad:**
```go
func loggingAndAuthMiddleware(next http.Handler) http.Handler {
    // Don't combine multiple responsibilities
}
```

### Make Middleware Configurable

Allow middleware to be configured for different use cases:

```go
// Good: Configurable middleware
func rateLimitMiddleware(requestsPerSecond int, burstSize int) func(http.Handler) http.Handler {
    limiter := NewRateLimiter(requestsPerSecond, burstSize)
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if !limiter.Allow(getClientID(r)) {
                http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

### Use Context for Request-Scoped Data

Pass data between middleware using `context.Context`:

```go
type contextKey string

const userKey contextKey = "user"

// Store in context
ctx := context.WithValue(r.Context(), userKey, user)
r = r.WithContext(ctx)

// Retrieve from context
user, ok := r.Context().Value(userKey).(User)
```

---

## Middleware Ordering

The order in which middleware is applied matters significantly.

### Recommended Ordering

```
1. Recovery (panic recovery) - Should be first to catch all panics
2. Request ID - For tracing throughout the request
3. Logging - Log with request ID
4. Timeout - Set request timeout early
5. CORS - Handle CORS before authentication
6. Authentication - Verify identity
7. Authorization - Check permissions
8. Rate Limiting - Limit authenticated users differently
9. Compression - Compress outgoing responses
10. Business Logic Handler
```

**Example:**

```go
handler := businessLogicHandler

// Apply in reverse order (innermost first)
handler = compressionMiddleware(handler)
handler = rateLimitMiddleware(handler)
handler = authorizationMiddleware(handler)
handler = authenticationMiddleware(handler)
handler = corsMiddleware(handler)
handler = timeoutMiddleware(handler)
handler = loggingMiddleware(handler)
handler = requestIDMiddleware(handler)
handler = recoveryMiddleware(handler)
```

### Why Order Matters

**Recovery must be first:**
```go
// Correct: Recovery catches all panics
recovery -> logging -> auth -> handler

// Wrong: Panic in auth won't be caught
logging -> auth -> recovery -> handler
```

**Logging after Request ID:**
```go
// Correct: Logs include request ID
requestID -> logging -> handler

// Wrong: Logs won't have request ID
logging -> requestID -> handler
```

---

## Performance Considerations

### Avoid Expensive Operations

Middleware runs on every request. Keep it fast.

**Good:**
```go
// Fast: Check in-memory cache
func authMiddleware(cache *Cache) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            token := r.Header.Get("Authorization")
            if user, exists := cache.Get(token); exists {
                // Fast path
                ctx := context.WithValue(r.Context(), userKey, user)
                next.ServeHTTP(w, r.WithContext(ctx))
                return
            }
            // Slow path: database lookup
            // ...
        })
    }
}
```

**Bad:**
```go
// Slow: Database query on every request
func authMiddleware(db *DB) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            token := r.Header.Get("Authorization")
            user := db.FindUserByToken(token) // Database query every time!
            // ...
        })
    }
}
```

### Use Pooling for Resources

Reuse expensive resources:

```go
var gzipWriterPool = sync.Pool{
    New: func() interface{} {
        return gzip.NewWriter(nil)
    },
}

func compressionMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        gz := gzipWriterPool.Get().(*gzip.Writer)
        defer gzipWriterPool.Put(gz)
        
        gz.Reset(w)
        defer gz.Close()
        
        // Use gz...
    })
}
```

### Conditional Execution

Skip middleware logic when not needed:

```go
func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        origin := r.Header.Get("Origin")
        if origin == "" {
            // No CORS needed, skip processing
            next.ServeHTTP(w, r)
            return
        }
        
        // CORS processing...
    })
}
```

---

## Error Handling

### Return Early on Errors

Don't call `next.ServeHTTP()` if there's an error:

```go
func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if token == "" {
            http.Error(w, "Missing token", http.StatusUnauthorized)
            return // Stop here, don't call next
        }
        
        next.ServeHTTP(w, r)
    })
}
```

### Provide Meaningful Error Messages

Help clients understand what went wrong:

```go
// Good
http.Error(w, "Invalid API key format. Expected: Bearer <key>", http.StatusUnauthorized)

// Bad
http.Error(w, "Error", http.StatusUnauthorized)
```

### Log Errors with Context

Include request ID and relevant details:

```go
requestID := getRequestID(r.Context())
log.Printf("[RequestID: %s] [Auth] Failed to validate token: %v", requestID, err)
```

---

## Testing Strategies

### Test Middleware Independently

```go
func TestAuthMiddleware_ValidToken(t *testing.T) {
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    })
    
    middleware := authMiddleware(handler)
    
    req := httptest.NewRequest("GET", "/test", nil)
    req.Header.Set("Authorization", "Bearer valid_token")
    w := httptest.NewRecorder()
    
    middleware.ServeHTTP(w, req)
    
    if w.Code != http.StatusOK {
        t.Errorf("Expected 200, got %d", w.Code)
    }
}
```

### Test Middleware Chains

```go
func TestMiddlewareChain(t *testing.T) {
    handler := http.HandlerFunc(mockHandler)
    
    chained := chain(handler,
        loggingMiddleware,
        authMiddleware,
        rateLimitMiddleware(5, time.Minute),
    )
    
    // Test the full chain
    req := httptest.NewRequest("GET", "/test", nil)
    req.Header.Set("Authorization", "Bearer valid_token")
    w := httptest.NewRecorder()
    
    chained.ServeHTTP(w, req)
    // Assertions...
}
```

### Use Table-Driven Tests

```go
func TestAuthMiddleware(t *testing.T) {
    tests := []struct {
        name           string
        authHeader     string
        expectedStatus int
    }{
        {"No header", "", http.StatusUnauthorized},
        {"Invalid format", "InvalidFormat", http.StatusUnauthorized},
        {"Invalid token", "Bearer invalid", http.StatusUnauthorized},
        {"Valid token", "Bearer valid_token", http.StatusOK},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation...
        })
    }
}
```

---

## Common Pitfalls

### 1. Modifying Request After Calling next.ServeHTTP()

**Wrong:**
```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        next.ServeHTTP(w, r)
        
        // Too late! Response already sent
        w.Header().Set("X-Custom", "value")
    })
}
```

**Correct:**
```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Set headers before calling next
        w.Header().Set("X-Custom", "value")
        
        next.ServeHTTP(w, r)
    })
}
```

### 2. Not Calling next.ServeHTTP()

**Wrong:**
```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Println("Request received")
        // Forgot to call next.ServeHTTP()!
    })
}
```

### 3. Calling next.ServeHTTP() Multiple Times

**Wrong:**
```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        next.ServeHTTP(w, r) // First call
        next.ServeHTTP(w, r) // Wrong! Called twice
    })
}
```

### 4. Race Conditions in Stateful Middleware

**Wrong:**
```go
type counter struct {
    count int // Not thread-safe!
}

func (c *counter) middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        c.count++ // Race condition!
        next.ServeHTTP(w, r)
    })
}
```

**Correct:**
```go
type counter struct {
    count int64 // Use atomic operations
}

func (c *counter) middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        atomic.AddInt64(&c.count, 1) // Thread-safe
        next.ServeHTTP(w, r)
    })
}
```

### 5. Not Using Context Properly

**Wrong:**
```go
var currentUser *User // Global variable - not request-scoped!

func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        currentUser = &User{ID: "123"} // Race condition!
        next.ServeHTTP(w, r)
    })
}
```

**Correct:**
```go
func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        user := &User{ID: "123"}
        ctx := context.WithValue(r.Context(), userKey, user)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

---

## When to Use Middleware

### ✅ Use Middleware For:

- **Cross-cutting concerns**: Logging, metrics, tracing
- **Request preprocessing**: Authentication, validation, parsing
- **Response postprocessing**: Compression, formatting
- **Common functionality**: CORS, rate limiting, timeouts
- **Security**: Authentication, authorization, input sanitization

### ❌ Don't Use Middleware For:

- **Business logic**: Keep business logic in handlers
- **Route-specific logic**: Use handler functions instead
- **Complex state management**: Use services/repositories
- **Heavy computation**: Move to background workers

**Example of what NOT to do:**
```go
// Bad: Business logic in middleware
func calculateOrderTotalMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // This is business logic, not middleware concern!
        order := getOrderFromRequest(r)
        total := calculateTotal(order)
        applyDiscounts(order, total)
        // ...
    })
}
```

---

## Summary

### Key Takeaways

1. **Keep middleware focused** - Single responsibility
2. **Order matters** - Recovery first, business logic last
3. **Optimize performance** - Cache, pool, early returns
4. **Use context** - Pass request-scoped data safely
5. **Test thoroughly** - Unit tests and integration tests
6. **Handle errors early** - Return before calling next
7. **Avoid pitfalls** - Thread safety, proper flow control

### Further Reading

- [Concepts](./concepts.md) - Core middleware concepts
- [Comparison](./comparison.md) - Framework comparisons
- [Examples](../examples/) - Practical implementations
