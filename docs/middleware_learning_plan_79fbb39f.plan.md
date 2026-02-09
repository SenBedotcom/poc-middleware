---
name: Middleware Learning Plan
overview: A comprehensive hands-on plan to learn middleware concepts through theory, diagrams, and practical Go examples, progressing from basic to advanced implementations.
todos:
  - id: setup-project
    content: Initialize Go module and create project structure with examples and docs folders
    status: completed
  - id: basic-examples
    content: Create Phase 1 examples (basic logger, multiple middleware, conditional middleware)
    status: completed
  - id: practical-examples
    content: Create Phase 2 examples (auth, rate limiting, CORS, request ID)
    status: completed
  - id: advanced-examples
    content: Create Phase 3 examples (error recovery, compression, custom framework)
    status: completed
  - id: testing-docs
    content: Create Phase 4 testing examples and documentation (testing, best practices)
    status: completed
  - id: main-readme
    content: Create comprehensive README.md with learning path and quick start guide
    status: completed
isProject: false
---

# Middleware Learning Plan

## What is Middleware?

**Middleware** is software that sits between two layers of an application, intercepting and processing requests/responses. In web development, middleware functions execute between receiving a request and sending a response.

Think of middleware like security checkpoints at an airport:

- Each checkpoint (middleware) inspects your ticket (request)
- You pass through multiple checkpoints in sequence
- Each checkpoint can approve, modify, or reject you
- Finally, you reach your gate (handler)

## How Middleware Works

```mermaid
flowchart LR
    Client[Client Request] --> MW1[Middleware 1<br/>Logger]
    MW1 --> MW2[Middleware 2<br/>Auth]
    MW2 --> MW3[Middleware 3<br/>CORS]
    MW3 --> Handler[Final Handler]
    Handler --> Response[Response]
    Response --> Client
```

**Request Flow:**

1. Request enters the application
2. Passes through middleware chain (MW1 → MW2 → MW3)
3. Each middleware can:

   - Inspect/modify the request
   - Execute code before the handler
   - Call `next()` to pass to next middleware
   - Stop the chain (return early with response)
   - Execute code after the handler (on response)

4. Finally reaches the route handler
5. Response travels back through the chain

## Learning Structure

### Phase 1: Foundation Examples

Create basic middleware implementations to understand core concepts:

**[examples/01-basic-logger/main.go](examples/01-basic-logger/main.go)**

- Simple logging middleware that prints request details
- Demonstrates the basic middleware pattern in Go
- Shows `next()` concept with `http.Handler` wrapping

**[examples/02-multiple-middleware/main.go](examples/02-multiple-middleware/main.go)**

- Chain multiple middleware together
- Logger → Timer → Handler
- Understand execution order (request flow vs response flow)

**[examples/03-conditional-middleware/main.go](examples/03-conditional-middleware/main.go)**

- Middleware that can stop the chain
- Auth middleware that rejects unauthorized requests
- Shows early return without calling next

### Phase 2: Practical Middleware

Real-world middleware implementations:

**[examples/04-authentication/main.go](examples/04-authentication/main.go)**

- JWT token validation
- API key checking
- Role-based access control

**[examples/05-rate-limiting/main.go](examples/05-rate-limiting/main.go)**

- Request rate limiting per IP
- Prevent abuse and DDoS
- Using token bucket algorithm

**[examples/06-cors/main.go](examples/06-cors/main.go)**

- Cross-Origin Resource Sharing
- Handle preflight requests
- Configure allowed origins/methods

**[examples/07-request-id/main.go](examples/07-request-id/main.go)**

- Generate unique request IDs
- Add to context for tracing
- Include in response headers

### Phase 3: Advanced Concepts

Framework-agnostic and advanced patterns:

**[examples/08-error-recovery/main.go](examples/08-error-recovery/main.go)**

- Panic recovery middleware
- Graceful error handling
- Logging stack traces

**[examples/09-compression/main.go](examples/09-compression/main.go)**

- Gzip response compression
- Content negotiation
- Performance optimization

**[examples/10-custom-framework/main.go](examples/10-custom-framework/main.go)**

- Build your own middleware framework
- Understand popular frameworks (Gin, Echo, Chi)
- Implement middleware chaining from scratch

### Phase 4: Testing & Best Practices

**[examples/11-testing/main.go](examples/11-testing/main.go)** and **[examples/11-testing/middleware_test.go](examples/11-testing/middleware_test.go)**

- Unit testing middleware
- Integration testing with httptest
- Mocking dependencies

**[docs/best-practices.md](docs/best-practices.md)**

- When to use middleware vs handlers
- Performance considerations
- Common pitfalls
- Middleware ordering importance

## Key Concepts to Master

1. **Handler Wrapping Pattern**: Middleware wraps handlers like Russian dolls
2. **Request/Response Context**: Passing data through the chain
3. **Execution Order**: FIFO for requests, LIFO for responses
4. **Early Termination**: When and how to stop the chain
5. **Stateful vs Stateless**: Managing middleware state safely
6. **Error Handling**: Propagating errors through the chain

## Project Structure

```
poc-middleware/
├── examples/
│   ├── 01-basic-logger/
│   ├── 02-multiple-middleware/
│   ├── 03-conditional-middleware/
│   ├── 04-authentication/
│   ├── 05-rate-limiting/
│   ├── 06-cors/
│   ├── 07-request-id/
│   ├── 08-error-recovery/
│   ├── 09-compression/
│   ├── 10-custom-framework/
│   └── 11-testing/
├── docs/
│   ├── concepts.md
│   ├── best-practices.md
│   └── comparison.md (comparing Go frameworks)
├── go.mod
└── README.md
```

## Execution Flow Diagram

```mermaid
sequenceDiagram
    participant C as Client
    participant L as Logger MW
    participant A as Auth MW
    participant H as Handler
    
    C->>L: HTTP Request
    Note over L: Log request
    L->>A: next()
    Note over A: Check token
    A->>H: next()
    Note over H: Process request
    H->>A: Response
    Note over A: Add headers
    A->>L: Response
    Note over L: Log response
    L->>C: HTTP Response
```

## Popular Go Frameworks Using Middleware

1. **Gin** - Uses middleware with `gin.HandlerFunc`
2. **Echo** - Middleware with `echo.MiddlewareFunc`
3. **Chi** - Standard `http.Handler` middleware
4. **Fiber** - Express.js-like middleware
5. **Native net/http** - Using `http.Handler` wrapping

Each example will show both standard library implementation and framework-specific approaches where relevant.