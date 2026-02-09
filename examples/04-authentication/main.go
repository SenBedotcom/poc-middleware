package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

// User represents an authenticated user
type User struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
}

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const userContextKey contextKey = "user"

// In-memory store for API keys (in production, use a database)
var apiKeys = map[string]User{
	"key_user_123": {
		ID:       "1",
		Username: "john_doe",
		Roles:    []string{"user"},
	},
	"key_admin_456": {
		ID:       "2",
		Username: "admin",
		Roles:    []string{"user", "admin"},
	},
}

// apiKeyAuthMiddleware validates API key from header
func apiKeyAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract API key from header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			log.Printf("[Auth] No Authorization header")
			respondWithError(w, http.StatusUnauthorized, "Missing authorization header")
			return
		}

		// Expected format: "Bearer <api-key>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			log.Printf("[Auth] Invalid authorization format")
			respondWithError(w, http.StatusUnauthorized, "Invalid authorization format")
			return
		}

		apiKey := parts[1]

		// Lookup user by API key
		user, exists := apiKeys[apiKey]
		if !exists {
			log.Printf("[Auth] Invalid API key: %s", apiKey)
			respondWithError(w, http.StatusUnauthorized, "Invalid API key")
			return
		}

		log.Printf("[Auth] ✓ Authenticated user: %s", user.Username)

		// Add user to request context
		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// requireRoleMiddleware checks if user has required role
func requireRoleMiddleware(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get user from context
			user, ok := r.Context().Value(userContextKey).(User)
			if !ok {
				log.Printf("[Role] No user in context")
				respondWithError(w, http.StatusUnauthorized, "Authentication required")
				return
			}

			// Check if user has required role
			hasRole := false
			for _, userRole := range user.Roles {
				if userRole == role {
					hasRole = true
					break
				}
			}

			if !hasRole {
				log.Printf("[Role] User %s doesn't have role: %s", user.Username, role)
				respondWithError(w, http.StatusForbidden, "Insufficient permissions")
				return
			}

			log.Printf("[Role] ✓ User %s has role: %s", user.Username, role)
			next.ServeHTTP(w, r)
		})
	}
}

// jwtAuthMiddleware validates JWT tokens (simplified version)
// In production, use a proper JWT library like github.com/golang-jwt/jwt
func jwtAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondWithError(w, http.StatusUnauthorized, "Missing authorization header")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			respondWithError(w, http.StatusUnauthorized, "Invalid authorization format")
			return
		}

		token := parts[1]

		// Simplified JWT validation (in production, properly decode and verify JWT)
		if token != "valid_jwt_token_here" {
			log.Printf("[JWT] Invalid token")
			respondWithError(w, http.StatusUnauthorized, "Invalid JWT token")
			return
		}

		log.Printf("[JWT] ✓ Valid JWT token")

		// In production, decode JWT and extract user info
		user := User{
			ID:       "jwt_user_1",
			Username: "jwt_user",
			Roles:    []string{"user"},
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Handlers

func publicHandler(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, map[string]string{
		"message": "This is a public endpoint",
	})
}

func protectedHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userContextKey).(User)
	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "This is a protected endpoint",
		"user":    user,
	})
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userContextKey).(User)
	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Welcome to admin panel",
		"user":    user,
	})
}

// Helper functions

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

func main() {
	mux := http.NewServeMux()

	// Public endpoint - no authentication
	mux.Handle("/public", http.HandlerFunc(publicHandler))

	// Protected endpoint - requires API key authentication
	mux.Handle("/protected", chain(
		http.HandlerFunc(protectedHandler),
		apiKeyAuthMiddleware,
	))

	// Admin endpoint - requires API key + admin role
	mux.Handle("/admin", chain(
		http.HandlerFunc(adminHandler),
		apiKeyAuthMiddleware,
		requireRoleMiddleware("admin"),
	))

	// JWT protected endpoint
	mux.Handle("/jwt-protected", chain(
		http.HandlerFunc(protectedHandler),
		jwtAuthMiddleware,
	))

	log.Println("Server starting on :8080")
	log.Println("\nAvailable API keys:")
	log.Println("  User:  key_user_123 (roles: user)")
	log.Println("  Admin: key_admin_456 (roles: user, admin)")
	log.Println("\nTry these commands:")
	log.Println("1. curl http://localhost:8080/public")
	log.Println("2. curl http://localhost:8080/protected")
	log.Println("3. curl -H 'Authorization: Bearer key_user_123' http://localhost:8080/protected")
	log.Println("4. curl -H 'Authorization: Bearer key_user_123' http://localhost:8080/admin")
	log.Println("5. curl -H 'Authorization: Bearer key_admin_456' http://localhost:8080/admin")
	log.Println("6. curl -H 'Authorization: Bearer valid_jwt_token_here' http://localhost:8080/jwt-protected")

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Fatal(server.ListenAndServe())
}
