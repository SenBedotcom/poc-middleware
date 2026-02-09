package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"time"
)

// contextKey for request ID
type contextKey string

const requestIDKey contextKey = "requestID"

// RecoveryConfig configures the recovery middleware
type RecoveryConfig struct {
	PrintStack       bool
	LogStackToFile   bool
	EnableStackTrace bool
	OnPanic          func(interface{}, []byte)
}

// DefaultRecoveryConfig returns default configuration
func DefaultRecoveryConfig() *RecoveryConfig {
	return &RecoveryConfig{
		PrintStack:       true,
		LogStackToFile:   false,
		EnableStackTrace: true,
		OnPanic:          nil,
	}
}

// recoveryMiddleware recovers from panics and returns 500 error
func recoveryMiddleware(config *RecoveryConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					requestID := getRequestID(r.Context())

					// Get stack trace
					stack := debug.Stack()

					// Log the panic
					log.Printf("[RequestID: %s] [Recovery] ❌ PANIC RECOVERED: %v", requestID, err)
					if config.EnableStackTrace && config.PrintStack {
						log.Printf("[RequestID: %s] [Recovery] Stack trace:\n%s", requestID, stack)
					}

					// Call custom panic handler if provided
					if config.OnPanic != nil {
						config.OnPanic(err, stack)
					}

					// Return 500 error to client
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					fmt.Fprintf(w, `{"error": "Internal server error", "request_id": "%s"}`, requestID)
					fmt.Fprintln(w)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// requestIDMiddleware adds request ID to context
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("%d", time.Now().UnixNano())
		}
		w.Header().Set("X-Request-ID", requestID)
		ctx := context.WithValue(r.Context(), requestIDKey, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// getRequestID extracts request ID from context
func getRequestID(ctx context.Context) string {
	if requestID, ok := ctx.Value(requestIDKey).(string); ok {
		return requestID
	}
	return "unknown"
}

// loggingMiddleware logs requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := getRequestID(r.Context())
		log.Printf("[RequestID: %s] [Logger] %s %s", requestID, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("[RequestID: %s] [Logger] Completed in %v", requestID, time.Since(start))
	})
}

// Handlers demonstrating different panic scenarios

func normalHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "This is a normal handler that works fine!\n")
}

func panicHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] About to panic!")
	panic("Something went terribly wrong!")
}

func nilPointerHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] Accessing nil pointer...")
	var data *map[string]string
	// This will panic with nil pointer dereference
	value := (*data)["key"]
	fmt.Fprintf(w, "Value: %s\n", value)
}

func divideByZeroHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] Dividing by zero...")
	x := 10
	y := 0
	// This will panic with integer divide by zero
	result := x / y
	fmt.Fprintf(w, "Result: %d\n", result)
}

func arrayOutOfBoundsHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] Accessing array out of bounds...")
	arr := []int{1, 2, 3}
	// This will panic with index out of range
	value := arr[10]
	fmt.Fprintf(w, "Value: %d\n", value)
}

func nestedPanicHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] Nested function that panics...")
	
	// Simulate nested function calls
	func() {
		func() {
			func() {
				panic("Panic in deeply nested function!")
			}()
		}()
	}()
	
	fmt.Fprintf(w, "This will never execute\n")
}

func slowPanicHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] Processing... will panic after delay")
	time.Sleep(2 * time.Second)
	panic("Delayed panic after processing!")
}

func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

func main() {
	mux := http.NewServeMux()

	// Configure recovery middleware
	recoveryConfig := DefaultRecoveryConfig()
	recoveryConfig.OnPanic = func(err interface{}, stack []byte) {
		// Custom panic handler - could send to error tracking service
		log.Printf("[CustomHandler] Panic captured: %v", err)
		log.Printf("[CustomHandler] Could send this to Sentry, Rollbar, etc.")
	}

	// Normal endpoint
	mux.Handle("/normal", chain(
		http.HandlerFunc(normalHandler),
		loggingMiddleware,
		recoveryMiddleware(recoveryConfig),
		requestIDMiddleware,
	))

	// Panic scenarios
	mux.Handle("/panic", chain(
		http.HandlerFunc(panicHandler),
		loggingMiddleware,
		recoveryMiddleware(recoveryConfig),
		requestIDMiddleware,
	))

	mux.Handle("/nil-pointer", chain(
		http.HandlerFunc(nilPointerHandler),
		loggingMiddleware,
		recoveryMiddleware(recoveryConfig),
		requestIDMiddleware,
	))

	mux.Handle("/divide-zero", chain(
		http.HandlerFunc(divideByZeroHandler),
		loggingMiddleware,
		recoveryMiddleware(recoveryConfig),
		requestIDMiddleware,
	))

	mux.Handle("/array-bounds", chain(
		http.HandlerFunc(arrayOutOfBoundsHandler),
		loggingMiddleware,
		recoveryMiddleware(recoveryConfig),
		requestIDMiddleware,
	))

	mux.Handle("/nested-panic", chain(
		http.HandlerFunc(nestedPanicHandler),
		loggingMiddleware,
		recoveryMiddleware(recoveryConfig),
		requestIDMiddleware,
	))

	mux.Handle("/slow-panic", chain(
		http.HandlerFunc(slowPanicHandler),
		loggingMiddleware,
		recoveryMiddleware(recoveryConfig),
		requestIDMiddleware,
	))

	// Endpoint without recovery middleware (server will crash!)
	mux.HandleFunc("/unprotected-panic", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[Handler] This panic is NOT protected!")
		log.Printf("[Handler] Server will crash!")
		panic("UNPROTECTED PANIC - SERVER WILL CRASH!")
	})

	log.Println("Server starting on :8080")
	log.Println("\nRecovery Middleware Demo - Try these endpoints:")
	log.Println("  ✓ /normal           - Works normally")
	log.Println("  ✓ /panic            - Explicit panic")
	log.Println("  ✓ /nil-pointer      - Nil pointer dereference")
	log.Println("  ✓ /divide-zero      - Division by zero")
	log.Println("  ✓ /array-bounds     - Array index out of bounds")
	log.Println("  ✓ /nested-panic     - Panic in nested functions")
	log.Println("  ✓ /slow-panic       - Panic after delay")
	log.Println("  ❌ /unprotected-panic - NO RECOVERY (will crash server!)")
	log.Println("\nAll protected endpoints will return 500 but server stays alive!")
	log.Println("\nTry: curl http://localhost:8080/panic")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
