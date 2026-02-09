package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// loggingMiddleware is a simple middleware that logs request details
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Code executed BEFORE the handler
		start := time.Now()
		log.Printf("Started %s %s", r.Method, r.URL.Path)

		// Call the next handler in the chain
		next.ServeHTTP(w, r)

		// Code executed AFTER the handler
		duration := time.Since(start)
		log.Printf("Completed %s %s in %v", r.Method, r.URL.Path, duration)
	})
}

// helloHandler is our main handler
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, Middleware World!\n")
}

func main() {
	// Create our handler
	handler := http.HandlerFunc(helloHandler)

	// Wrap it with logging middleware
	wrappedHandler := loggingMiddleware(handler)

	// Start the server
	log.Println("Server starting on :8080")
	log.Println("Try: curl http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", wrappedHandler))
}
