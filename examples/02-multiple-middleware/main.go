package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// loggingMiddleware logs request details
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[Logger] Before: %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("[Logger] After: %s %s", r.Method, r.URL.Path)
	})
}

// timingMiddleware measures request duration
func timingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("[Timer] Before: Starting request")

		next.ServeHTTP(w, r)

		duration := time.Since(start)
		log.Printf("[Timer] After: Request took %v", duration)
	})
}

// headerMiddleware adds custom headers to response
func headerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[Header] Before: Adding custom headers")
		w.Header().Set("X-Custom-Header", "Middleware-Demo")
		w.Header().Set("X-Powered-By", "Go-Middleware")

		next.ServeHTTP(w, r)

		log.Printf("[Header] After: Headers added")
	})
}

// helloHandler is our main handler
func helloHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] Processing request")
	// Simulate some work
	time.Sleep(100 * time.Millisecond)
	fmt.Fprintf(w, "Hello from chained middleware!\n")
}

// chain is a helper function to chain middleware
func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	// Apply middleware in reverse order so they execute in the order listed
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

func main() {
	handler := http.HandlerFunc(helloHandler)

	// Chain multiple middleware together
	// Execution order: logging -> timing -> header -> handler
	wrappedHandler := chain(handler,
		loggingMiddleware,
		timingMiddleware,
		headerMiddleware,
	)

	log.Println("Server starting on :8080")
	log.Println("Try: curl -v http://localhost:8080")
	log.Println("\nNotice the execution order:")
	log.Println("Request:  Logger -> Timer -> Header -> Handler")
	log.Println("Response: Handler -> Header -> Timer -> Logger")
	log.Fatal(http.ListenAndServe(":8080", wrappedHandler))
}
