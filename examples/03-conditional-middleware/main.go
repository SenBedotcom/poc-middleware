package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

// authMiddleware checks for a valid API key
// If the key is invalid, it stops the chain and returns 401
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		
		log.Printf("[Auth] Checking API key: %s", apiKey)
		
		// Check if API key is valid
		if apiKey == "" {
			log.Printf("[Auth] ❌ No API key provided")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "Error: API key required\n")
			return // STOP THE CHAIN - don't call next.ServeHTTP
		}
		
		if apiKey != "secret123" {
			log.Printf("[Auth] ❌ Invalid API key")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "Error: Invalid API key\n")
			return // STOP THE CHAIN
		}
		
		log.Printf("[Auth] ✓ API key valid, proceeding to next handler")
		// API key is valid, continue to next handler
		next.ServeHTTP(w, r)
	})
}

// roleMiddleware checks if user has required role
func roleMiddleware(requiredRole string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole := r.Header.Get("X-User-Role")
			
			log.Printf("[Role] Required: %s, Got: %s", requiredRole, userRole)
			
			if !strings.EqualFold(userRole, requiredRole) {
				log.Printf("[Role] ❌ Forbidden: user doesn't have %s role", requiredRole)
				w.WriteHeader(http.StatusForbidden)
				fmt.Fprintf(w, "Error: Requires %s role\n", requiredRole)
				return // STOP THE CHAIN
			}
			
			log.Printf("[Role] ✓ User has required role")
			next.ServeHTTP(w, r)
		})
	}
}

// loggingMiddleware logs requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[Logger] %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// publicHandler - accessible to everyone
func publicHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] Public endpoint accessed")
	fmt.Fprintf(w, "Welcome to the public endpoint!\n")
}

// protectedHandler - requires authentication
func protectedHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] Protected endpoint accessed")
	fmt.Fprintf(w, "Welcome to the protected endpoint!\nYou are authenticated.\n")
}

// adminHandler - requires authentication and admin role
func adminHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Handler] Admin endpoint accessed")
	fmt.Fprintf(w, "Welcome to the admin panel!\nYou have admin privileges.\n")
}

// chain is a helper function to chain middleware
func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

func main() {
	mux := http.NewServeMux()

	// Public route - no authentication required
	mux.Handle("/public", chain(
		http.HandlerFunc(publicHandler),
		loggingMiddleware,
	))

	// Protected route - authentication required
	mux.Handle("/protected", chain(
		http.HandlerFunc(protectedHandler),
		loggingMiddleware,
		authMiddleware,
	))

	// Admin route - authentication + admin role required
	mux.Handle("/admin", chain(
		http.HandlerFunc(adminHandler),
		loggingMiddleware,
		authMiddleware,
		roleMiddleware("admin"),
	))

	log.Println("Server starting on :8080")
	log.Println("\nTry these commands:")
	log.Println("1. Public (no auth):     curl http://localhost:8080/public")
	log.Println("2. Protected (no key):   curl http://localhost:8080/protected")
	log.Println("3. Protected (valid):    curl -H 'X-API-Key: secret123' http://localhost:8080/protected")
	log.Println("4. Admin (no role):      curl -H 'X-API-Key: secret123' http://localhost:8080/admin")
	log.Println("5. Admin (with role):    curl -H 'X-API-Key: secret123' -H 'X-User-Role: admin' http://localhost:8080/admin")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
