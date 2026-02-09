package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// contextKey for storing values in context
type contextKey string

const (
	userContextKey      contextKey = "user"
	requestIDContextKey contextKey = "request_id"
)

// User represents an authenticated user
type User struct {
	ID       string
	Username string
	Role     string
}

// =====================================================
// Middleware Functions
// =====================================================

// LoggingMiddleware logs HTTP requests
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("[Logger] %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("[Logger] Completed in %v", time.Since(start))
	})
}

// AuthMiddleware validates authentication
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		
		if authHeader == "" {
			http.Error(w, "Missing authorization header", http.StatusUnauthorized)
			return
		}
		
		// Extract token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
			return
		}
		
		token := parts[1]
		
		// Validate token (simplified)
		user := validateToken(token)
		if user == nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		
		// Add user to context
		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRoleMiddleware checks if user has required role
func RequireRoleMiddleware(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUserFromContext(r.Context())
			if user == nil {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}
			
			if user.Role != role {
				http.Error(w, "Insufficient permissions", http.StatusForbidden)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// RequestIDMiddleware adds request ID to context
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		
		w.Header().Set("X-Request-ID", requestID)
		ctx := context.WithValue(r.Context(), requestIDContextKey, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RateLimitMiddleware implements simple rate limiting
func RateLimitMiddleware(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	requests := make(map[string][]time.Time)
	
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIP := r.RemoteAddr
			now := time.Now()
			
			// Clean old requests
			validRequests := []time.Time{}
			for _, reqTime := range requests[clientIP] {
				if now.Sub(reqTime) < window {
					validRequests = append(validRequests, reqTime)
				}
			}
			
			// Check rate limit
			if len(validRequests) >= maxRequests {
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}
			
			// Add current request
			requests[clientIP] = append(validRequests, now)
			next.ServeHTTP(w, r)
		})
	}
}

// TimeoutMiddleware adds timeout to requests
func TimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()
			
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// =====================================================
// Helper Functions
// =====================================================

func validateToken(token string) *User {
	// Simplified token validation
	switch token {
	case "user_token":
		return &User{ID: "1", Username: "user1", Role: "user"}
	case "admin_token":
		return &User{ID: "2", Username: "admin1", Role: "admin"}
	default:
		return nil
	}
}

func generateRequestID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// GetUserFromContext retrieves user from context
func GetUserFromContext(ctx context.Context) *User {
	if user, ok := ctx.Value(userContextKey).(*User); ok {
		return user
	}
	return nil
}

// GetRequestIDFromContext retrieves request ID from context
func GetRequestIDFromContext(ctx context.Context) string {
	if requestID, ok := ctx.Value(requestIDContextKey).(string); ok {
		return requestID
	}
	return ""
}

// Chain helper function
func Chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// =====================================================
// Handlers
// =====================================================

func PublicHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Public endpoint\n")
}

func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	user := GetUserFromContext(r.Context())
	fmt.Fprintf(w, "Protected endpoint - User: %s\n", user.Username)
}

func AdminHandler(w http.ResponseWriter, r *http.Request) {
	user := GetUserFromContext(r.Context())
	fmt.Fprintf(w, "Admin endpoint - User: %s (Role: %s)\n", user.Username, user.Role)
}

// =====================================================
// Main
// =====================================================

func main() {
	mux := http.NewServeMux()
	
	// Public endpoint
	mux.Handle("/public", http.HandlerFunc(PublicHandler))
	
	// Protected endpoint
	mux.Handle("/protected", Chain(
		http.HandlerFunc(ProtectedHandler),
		AuthMiddleware,
		RequestIDMiddleware,
	))
	
	// Admin endpoint
	mux.Handle("/admin", Chain(
		http.HandlerFunc(AdminHandler),
		AuthMiddleware,
		RequireRoleMiddleware("admin"),
		RequestIDMiddleware,
	))
	
	// Rate limited endpoint
	mux.Handle("/api", Chain(
		http.HandlerFunc(PublicHandler),
		RateLimitMiddleware(5, time.Minute),
	))
	
	log.Println("Server starting on :8080")
	log.Println("\nTry these commands:")
	log.Println("1. curl http://localhost:8080/public")
	log.Println("2. curl -H 'Authorization: Bearer user_token' http://localhost:8080/protected")
	log.Println("3. curl -H 'Authorization: Bearer admin_token' http://localhost:8080/admin")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
