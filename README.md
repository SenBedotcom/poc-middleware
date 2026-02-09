# Go Middleware Learning Project

A comprehensive, hands-on guide to understanding and implementing middleware in Go. This project takes you from basic concepts to advanced patterns through 11 practical examples and detailed documentation.

## 🎯 What You'll Learn

- What middleware is and how it works
- The middleware pattern in Go's `net/http`
- Request/response flow and execution order
- Authentication and authorization
- Rate limiting and performance optimization
- Error recovery and panic handling
- Testing middleware effectively
- Building your own middleware framework

## 📚 Table of Contents

- [Quick Start](#quick-start)
- [What is Middleware?](#what-is-middleware)
- [Learning Path](#learning-path)
- [Examples Overview](#examples-overview)
- [Project Structure](#project-structure)
- [Documentation](#documentation)
- [Running Examples](#running-examples)
- [Testing](#testing)
- [Contributing](#contributing)

---

## Quick Start

```bash
# Clone or navigate to the project
cd poc-middleware

# Run your first example
go run examples/01-basic-logger/main.go

# In another terminal, test it
curl http://localhost:8080
```

---

## What is Middleware?

Middleware is software that sits between your web server and your application handlers, intercepting requests and responses to add functionality.

### The Airport Analogy

```
Passenger → Security Check → Passport Control → Customs → Gate → Airplane
```

Each checkpoint (middleware) can:
- **Inspect** your documents (request)
- **Modify** by adding stamps (modify request/response)
- **Reject** you (stop the chain)
- **Allow** you through (call next middleware)

### In Web Applications

```
HTTP Request → Logger → Auth → CORS → Rate Limit → Handler → Response
```

### Basic Example

```go
func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("Request: %s %s", r.Method, r.URL.Path)
        
        next.ServeHTTP(w, r) // Call next handler
        
        log.Printf("Response sent")
    })
}
```

---

## Learning Path

Follow this progression to master middleware concepts:

### Phase 1: Foundation (Start Here!)

**Time:** 30 minutes

Learn the core middleware pattern and execution flow.

1. **[01-basic-logger](examples/01-basic-logger/)** - Your first middleware
   - Simple logging
   - Before/after pattern
   - Understanding `next.ServeHTTP()`

2. **[02-multiple-middleware](examples/02-multiple-middleware/)** - Chaining middleware
   - Multiple middleware composition
   - Execution order (FIFO/LIFO)
   - Middleware helpers

3. **[03-conditional-middleware](examples/03-conditional-middleware/)** - Stopping the chain
   - Early termination
   - Authentication checks
   - Role-based access

### Phase 2: Practical Applications

**Time:** 1-2 hours

Implement real-world middleware used in production.

4. **[04-authentication](examples/04-authentication/)** - User authentication
   - API key validation
   - JWT tokens (simplified)
   - Context for user data

5. **[05-rate-limiting](examples/05-rate-limiting/)** - Request throttling
   - Token bucket algorithm
   - Sliding window
   - Per-client rate limits

6. **[06-cors](examples/06-cors/)** - Cross-origin requests
   - CORS headers
   - Preflight requests
   - Origin validation

7. **[07-request-id](examples/07-request-id/)** - Request tracing
   - Unique request IDs
   - Distributed tracing
   - Log correlation

### Phase 3: Advanced Patterns

**Time:** 1-2 hours

Master advanced techniques and patterns.

8. **[08-error-recovery](examples/08-error-recovery/)** - Panic handling
   - Graceful recovery
   - Stack traces
   - Error logging

9. **[09-compression](examples/09-compression/)** - Response compression
   - Gzip compression
   - Content negotiation
   - Performance optimization

10. **[10-custom-framework](examples/10-custom-framework/)** - Build your own
    - Framework architecture
    - Context design
    - Middleware chaining

### Phase 4: Production Ready

**Time:** 1 hour

Learn testing and best practices.

11. **[11-testing](examples/11-testing/)** - Testing middleware
    - Unit tests
    - Integration tests
    - httptest package

**Read Documentation:**
- [Best Practices](docs/best-practices.md)
- [Core Concepts](docs/concepts.md)
- [Framework Comparison](docs/comparison.md)

---

## Examples Overview

| # | Name | Concept | Difficulty |
|---|------|---------|------------|
| 01 | Basic Logger | Middleware fundamentals | ⭐ |
| 02 | Multiple Middleware | Chaining & order | ⭐ |
| 03 | Conditional Middleware | Early termination | ⭐ |
| 04 | Authentication | API keys, JWT | ⭐⭐ |
| 05 | Rate Limiting | Token bucket, sliding window | ⭐⭐ |
| 06 | CORS | Cross-origin requests | ⭐⭐ |
| 07 | Request ID | Distributed tracing | ⭐⭐ |
| 08 | Error Recovery | Panic handling | ⭐⭐⭐ |
| 09 | Compression | Gzip, performance | ⭐⭐⭐ |
| 10 | Custom Framework | Framework design | ⭐⭐⭐ |
| 11 | Testing | Unit & integration tests | ⭐⭐ |

---

## Project Structure

```
poc-middleware/
├── examples/
│   ├── 01-basic-logger/         # Simple logging middleware
│   ├── 02-multiple-middleware/  # Chaining multiple middleware
│   ├── 03-conditional-middleware/  # Auth with early termination
│   ├── 04-authentication/       # API keys and JWT
│   ├── 05-rate-limiting/        # Request throttling
│   ├── 06-cors/                 # Cross-origin requests
│   ├── 07-request-id/           # Request tracing
│   ├── 08-error-recovery/       # Panic recovery
│   ├── 09-compression/          # Gzip compression
│   ├── 10-custom-framework/     # Build your own framework
│   └── 11-testing/              # Testing strategies
├── docs/
│   ├── concepts.md              # Core concepts deep dive
│   ├── best-practices.md        # Production tips
│   └── comparison.md            # Framework comparison
├── go.mod
└── README.md
```

---

## Documentation

### 📖 Concepts

[**Core Concepts**](docs/concepts.md) - Deep dive into middleware theory
- What is middleware?
- How middleware works
- Execution flow
- Context and data passing
- Common patterns

### ✨ Best Practices

[**Best Practices**](docs/best-practices.md) - Production-ready tips
- Middleware ordering
- Performance optimization
- Error handling
- Testing strategies
- Common pitfalls

### 🔄 Framework Comparison

[**Framework Comparison**](docs/comparison.md) - Choose the right tool
- net/http (standard library)
- Gin
- Echo
- Chi
- Fiber

---

## Running Examples

Each example is a standalone Go program. Run them individually:

```bash
# Example 1: Basic Logger
go run examples/01-basic-logger/main.go

# Example 4: Authentication
go run examples/04-authentication/main.go

# Example 10: Custom Framework
go run examples/10-custom-framework/main.go
```

### Testing Examples

Most examples include curl commands in their output:

```bash
# Start the server
go run examples/03-conditional-middleware/main.go

# In another terminal, test different scenarios
curl http://localhost:8080/public
curl -H 'X-API-Key: secret123' http://localhost:8080/protected
curl -H 'X-API-Key: secret123' -H 'X-User-Role: admin' http://localhost:8080/admin
```

---

## Testing

Run all tests:

```bash
# Run tests in the testing example
cd examples/11-testing
go test -v

# Run with coverage
go test -v -cover

# Run benchmarks
go test -bench=.
```

### Test Output Example

```
=== RUN   TestAuthMiddleware_ValidToken
--- PASS: TestAuthMiddleware_ValidToken (0.00s)
=== RUN   TestAuthMiddleware_NoAuthHeader
--- PASS: TestAuthMiddleware_NoAuthHeader (0.00s)
=== RUN   TestRateLimitMiddleware_BlocksOverLimit
--- PASS: TestRateLimitMiddleware_BlocksOverLimit (0.00s)
PASS
coverage: 85.4% of statements
```

---

## Key Concepts

### 1. Middleware Signature

```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Code before handler
        next.ServeHTTP(w, r)
        // Code after handler
    })
}
```

### 2. Execution Order

```
Request Flow (FIFO):
  Logger → Auth → CORS → Handler

Response Flow (LIFO):
  Handler → CORS → Auth → Logger
```

### 3. Context for Data Passing

```go
// Store data
ctx := context.WithValue(r.Context(), userKey, user)
r = r.WithContext(ctx)

// Retrieve data
user := r.Context().Value(userKey).(User)
```

### 4. Chaining Helper

```go
func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
    for i := len(middlewares) - 1; i >= 0; i-- {
        handler = middlewares[i](handler)
    }
    return handler
}

// Usage
handler := chain(myHandler,
    loggingMiddleware,
    authMiddleware,
    corsMiddleware,
)
```

---

## Common Use Cases

### Authentication & Authorization

```go
// Verify identity
authMiddleware -> 

// Check permissions
roleMiddleware -> 

// Access resource
handler
```

### API Protection

```go
// Limit requests
rateLimitMiddleware -> 

// Validate input
validationMiddleware -> 

// Process request
handler
```

### Monitoring & Debugging

```go
// Add request ID
requestIDMiddleware -> 

// Log requests
loggingMiddleware -> 

// Track metrics
metricsMiddleware -> 

handler
```

---

## Real-World Example

Here's how middleware works in a production API:

```go
func main() {
    mux := http.NewServeMux()
    
    // Public endpoint
    mux.Handle("/api/public", 
        chain(publicHandler,
            loggingMiddleware,
            corsMiddleware,
        ),
    )
    
    // Protected endpoint
    mux.Handle("/api/users",
        chain(usersHandler,
            loggingMiddleware,
            recoveryMiddleware,
            requestIDMiddleware,
            corsMiddleware,
            rateLimitMiddleware(100),
            authMiddleware,
            requireRoleMiddleware("user"),
        ),
    )
    
    // Admin endpoint
    mux.Handle("/api/admin",
        chain(adminHandler,
            loggingMiddleware,
            recoveryMiddleware,
            requestIDMiddleware,
            authMiddleware,
            requireRoleMiddleware("admin"),
            auditMiddleware,
        ),
    )
    
    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

---

## Tips for Learning

1. **Start Simple** - Begin with example 01, understand it fully
2. **Run Each Example** - Don't just read the code, run it!
3. **Experiment** - Modify the examples, break things, fix them
4. **Read the Logs** - Watch the execution order in console output
5. **Test with curl** - Use the provided curl commands
6. **Read Documentation** - Review docs after each phase
7. **Build Something** - Create your own middleware after finishing

---

## Troubleshooting

### Port Already in Use

```bash
# Find process using port 8080
lsof -i :8080

# Kill the process
kill -9 <PID>

# Or change the port in the example code
http.ListenAndServe(":8081", handler)
```

### Import Errors

```bash
# Download dependencies
go mod tidy

# Or explicit download
go get github.com/gin-gonic/gin
```

---

## Next Steps

After completing this project:

1. **Explore Frameworks**
   - Try [Gin](https://github.com/gin-gonic/gin)
   - Try [Echo](https://github.com/labstack/echo)
   - Try [Chi](https://github.com/go-chi/chi)

2. **Build a Real Project**
   - REST API with authentication
   - Web application with sessions
   - Microservice with tracing

3. **Advanced Topics**
   - Distributed tracing (OpenTelemetry)
   - Service mesh (Istio, Linkerd)
   - API Gateways (Kong, Traefik)

---

## Resources

### Official Documentation
- [net/http Package](https://pkg.go.dev/net/http)
- [context Package](https://pkg.go.dev/context)
- [httptest Package](https://pkg.go.dev/net/http/httptest)

### Articles & Tutorials
- [Writing Middleware in Go](https://www.alexedwards.net/blog/making-and-using-middleware)
- [Go Web Examples - Middleware](https://gowebexamples.com/advanced-middleware/)

### Popular Middleware Libraries
- [Gorilla Handlers](https://github.com/gorilla/handlers)
- [CORS Middleware](https://github.com/rs/cors)
- [JWT Middleware](https://github.com/auth0/go-jwt-middleware)

---

## FAQ

**Q: Do I need to learn all frameworks?**  
A: No! Start with standard library. Learn one framework when you need it.

**Q: Which example should I start with?**  
A: Start with 01-basic-logger and follow the order.

**Q: Can I use this code in production?**  
A: These are educational examples. For production, use battle-tested libraries.

**Q: How long does it take to complete?**  
A: 4-6 hours if following all examples and reading documentation.

**Q: What's the prerequisite knowledge?**  
A: Basic Go knowledge and HTTP concepts.

---

## Contributing

Found an issue or want to improve an example?

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

---

## License

This project is for educational purposes. Feel free to use and modify as needed.

---

## Acknowledgments

Built with ❤️ to help developers understand middleware patterns in Go.

**Happy Learning! 🚀**

---

## Quick Reference Card

```go
// Basic Middleware
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Before
        next.ServeHTTP(w, r)
        // After
    })
}

// Configurable Middleware
func middleware(config Config) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Use config
            next.ServeHTTP(w, r)
        })
    }
}

// Early Termination
func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if !isAuthenticated(r) {
            http.Error(w, "Unauthorized", 401)
            return // Don't call next
        }
        next.ServeHTTP(w, r)
    })
}

// Context Usage
ctx := context.WithValue(r.Context(), key, value)
r = r.WithContext(ctx)
value := r.Context().Value(key)

// Chain Helper
handler := chain(myHandler, mw1, mw2, mw3)
```

---

**Start your journey:** `go run examples/01-basic-logger/main.go`
