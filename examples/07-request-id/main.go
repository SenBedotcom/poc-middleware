package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

// contextKey is a custom type for context keys
type contextKey string

const requestIDKey contextKey = "requestID"

// generateRequestID creates a unique request ID
func generateRequestID() string {
	// In production, use UUID or a more sophisticated ID generator
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 16)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// requestIDMiddleware generates or extracts request ID and adds it to context
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if request already has an ID (from upstream proxy or client)
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			// Generate new request ID
			requestID = generateRequestID()
		}

		// Add request ID to response headers
		w.Header().Set("X-Request-ID", requestID)

		// Add request ID to context for downstream handlers
		ctx := context.WithValue(r.Context(), requestIDKey, requestID)

		log.Printf("[RequestID: %s] New request: %s %s", requestID, r.Method, r.URL.Path)

		next.ServeHTTP(w, r.WithContext(ctx))

		log.Printf("[RequestID: %s] Request completed", requestID)
	})
}

// loggingMiddleware logs with request ID from context
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := getRequestID(r.Context())

		log.Printf("[RequestID: %s] [Logger] Started processing", requestID)

		next.ServeHTTP(w, r)

		duration := time.Since(start)
		log.Printf("[RequestID: %s] [Logger] Completed in %v", requestID, duration)
	})
}

// getRequestID extracts request ID from context
func getRequestID(ctx context.Context) string {
	if requestID, ok := ctx.Value(requestIDKey).(string); ok {
		return requestID
	}
	return "unknown"
}

// simulateService simulates calling another service with request ID propagation
func simulateService(ctx context.Context, serviceName string) string {
	requestID := getRequestID(ctx)
	log.Printf("[RequestID: %s] [%s] Processing...", requestID, serviceName)

	// Simulate some processing time
	time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)

	log.Printf("[RequestID: %s] [%s] Completed", requestID, serviceName)
	return fmt.Sprintf("%s processed", serviceName)
}

// Handlers

func userHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID := getRequestID(ctx)

	log.Printf("[RequestID: %s] [Handler] Processing user request", requestID)

	// Simulate calling multiple services
	authResult := simulateService(ctx, "AuthService")
	dbResult := simulateService(ctx, "DatabaseService")
	cacheResult := simulateService(ctx, "CacheService")

	fmt.Fprintf(w, "User Handler Response\n")
	fmt.Fprintf(w, "Request ID: %s\n\n", requestID)
	fmt.Fprintf(w, "Services called:\n")
	fmt.Fprintf(w, "- %s\n", authResult)
	fmt.Fprintf(w, "- %s\n", dbResult)
	fmt.Fprintf(w, "- %s\n", cacheResult)
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID := getRequestID(ctx)

	log.Printf("[RequestID: %s] [Handler] Processing order request", requestID)

	// Simulate processing
	paymentResult := simulateService(ctx, "PaymentService")
	inventoryResult := simulateService(ctx, "InventoryService")
	shippingResult := simulateService(ctx, "ShippingService")

	fmt.Fprintf(w, "Order Handler Response\n")
	fmt.Fprintf(w, "Request ID: %s\n\n", requestID)
	fmt.Fprintf(w, "Order processing steps:\n")
	fmt.Fprintf(w, "- %s\n", paymentResult)
	fmt.Fprintf(w, "- %s\n", inventoryResult)
	fmt.Fprintf(w, "- %s\n", shippingResult)
	fmt.Fprintf(w, "\nOrder completed successfully!\n")
}

func errorHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID := getRequestID(ctx)

	log.Printf("[RequestID: %s] [Handler] Error occurred!", requestID)

	// Simulate error
	w.WriteHeader(http.StatusInternalServerError)
	fmt.Fprintf(w, "Error occurred\n")
	fmt.Fprintf(w, "Request ID: %s\n", requestID)
	fmt.Fprintf(w, "\nPlease include this Request ID when contacting support.\n")
}

func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

func main() {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	mux := http.NewServeMux()

	// All endpoints use request ID middleware
	mux.Handle("/user", chain(
		http.HandlerFunc(userHandler),
		loggingMiddleware,
		requestIDMiddleware,
	))

	mux.Handle("/order", chain(
		http.HandlerFunc(orderHandler),
		loggingMiddleware,
		requestIDMiddleware,
	))

	mux.Handle("/error", chain(
		http.HandlerFunc(errorHandler),
		loggingMiddleware,
		requestIDMiddleware,
	))

	log.Println("Server starting on :8080")
	log.Println("\nRequest ID Middleware enables:")
	log.Println("  ✓ Unique ID for each request")
	log.Println("  ✓ Request tracing across services")
	log.Println("  ✓ Correlation of logs")
	log.Println("  ✓ Debugging and troubleshooting")
	log.Println("\nTry these commands:")
	log.Println("1. curl http://localhost:8080/user")
	log.Println("2. curl http://localhost:8080/order")
	log.Println("3. curl http://localhost:8080/error")
	log.Println("4. curl -H 'X-Request-ID: my-custom-id' http://localhost:8080/user")
	log.Println("\nWatch the console to see request IDs in all log messages!")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
