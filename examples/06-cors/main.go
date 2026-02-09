package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

// CORSConfig holds CORS configuration
type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           int // in seconds
}

// DefaultCORSConfig returns a permissive CORS configuration
func DefaultCORSConfig() *CORSConfig {
	return &CORSConfig{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // 5 minutes
	}
}

// StrictCORSConfig returns a strict CORS configuration for specific origins
func StrictCORSConfig(allowedOrigins []string) *CORSConfig {
	return &CORSConfig{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           3600, // 1 hour
	}
}

// corsMiddleware handles Cross-Origin Resource Sharing (CORS)
func corsMiddleware(config *CORSConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			// Check if origin is allowed
			allowedOrigin := ""
			if len(config.AllowedOrigins) == 1 && config.AllowedOrigins[0] == "*" {
				allowedOrigin = "*"
			} else {
				for _, allowed := range config.AllowedOrigins {
					if allowed == origin {
						allowedOrigin = origin
						break
					}
				}
			}

			if allowedOrigin == "" && origin != "" {
				log.Printf("[CORS] ❌ Origin not allowed: %s", origin)
				w.WriteHeader(http.StatusForbidden)
				fmt.Fprintf(w, "Origin not allowed\n")
				return
			}

			// Set CORS headers
			if allowedOrigin != "" {
				w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			}

			if config.AllowCredentials {
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}

			if len(config.ExposedHeaders) > 0 {
				w.Header().Set("Access-Control-Expose-Headers", strings.Join(config.ExposedHeaders, ", "))
			}

			// Handle preflight OPTIONS request
			if r.Method == "OPTIONS" {
				log.Printf("[CORS] Preflight request from %s", origin)

				w.Header().Set("Access-Control-Allow-Methods", strings.Join(config.AllowedMethods, ", "))
				w.Header().Set("Access-Control-Allow-Headers", strings.Join(config.AllowedHeaders, ", "))
				w.Header().Set("Access-Control-Max-Age", fmt.Sprintf("%d", config.MaxAge))

				w.WriteHeader(http.StatusNoContent)
				return
			}

			log.Printf("[CORS] ✓ Request allowed from %s", origin)
			next.ServeHTTP(w, r)
		})
	}
}

// Handlers

func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	users := []map[string]interface{}{
		{"id": 1, "name": "John Doe", "email": "john@example.com"},
		{"id": 2, "name": "Jane Smith", "email": "jane@example.com"},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", "12345")
	json.NewEncoder(w).Encode(users)
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
	var user map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user["id"] = 3
	user["created_at"] = "2024-01-01T00:00:00Z"

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func publicAPIHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"message": "This is a public API accessible from any origin",
		"method":  r.Method,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

func main() {
	mux := http.NewServeMux()

	// Public API with permissive CORS (allow all origins)
	publicCORS := corsMiddleware(DefaultCORSConfig())
	mux.Handle("/api/public", chain(
		http.HandlerFunc(publicAPIHandler),
		publicCORS,
	))

	// Strict API with specific allowed origins
	strictCORS := corsMiddleware(StrictCORSConfig([]string{
		"http://localhost:3000",
		"https://example.com",
		"https://app.example.com",
	}))

	mux.Handle("/api/users", chain(
		http.HandlerFunc(getUsersHandler),
		strictCORS,
	))

	mux.Handle("/api/users/create", chain(
		http.HandlerFunc(createUserHandler),
		strictCORS,
	))

	// Serve a test HTML page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		html := `<!DOCTYPE html>
<html>
<head>
    <title>CORS Test</title>
</head>
<body>
    <h1>CORS Middleware Test</h1>
    <button onclick="testPublicAPI()">Test Public API</button>
    <button onclick="testStrictAPI()">Test Strict API</button>
    <button onclick="testCreateUser()">Test Create User (POST)</button>
    <pre id="output"></pre>

    <script>
        const output = document.getElementById('output');

        async function testPublicAPI() {
            try {
                const response = await fetch('http://localhost:8080/api/public');
                const data = await response.json();
                output.textContent = 'Public API Response:\n' + JSON.stringify(data, null, 2);
            } catch (error) {
                output.textContent = 'Error: ' + error.message;
            }
        }

        async function testStrictAPI() {
            try {
                const response = await fetch('http://localhost:8080/api/users');
                const data = await response.json();
                output.textContent = 'Strict API Response:\n' + JSON.stringify(data, null, 2);
            } catch (error) {
                output.textContent = 'Error: ' + error.message;
            }
        }

        async function testCreateUser() {
            try {
                const response = await fetch('http://localhost:8080/api/users/create', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                    },
                    body: JSON.stringify({
                        name: 'New User',
                        email: 'newuser@example.com'
                    })
                });
                const data = await response.json();
                output.textContent = 'Create User Response:\n' + JSON.stringify(data, null, 2);
            } catch (error) {
                output.textContent = 'Error: ' + error.message;
            }
        }
    </script>
</body>
</html>`
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, html)
	})

	log.Println("Server starting on :8080")
	log.Println("\nCORS Configuration:")
	log.Println("  /api/public - Allows all origins (*)")
	log.Println("  /api/users  - Strict: localhost:3000, example.com, app.example.com")
	log.Println("\nTest CORS:")
	log.Println("1. Open http://localhost:8080 in your browser")
	log.Println("2. Open browser console and run:")
	log.Println("   fetch('http://localhost:8080/api/public').then(r => r.json()).then(console.log)")
	log.Println("3. Use curl:")
	log.Println("   curl -H 'Origin: http://localhost:3000' -v http://localhost:8080/api/users")
	log.Println("   curl -X OPTIONS -H 'Origin: http://localhost:3000' -H 'Access-Control-Request-Method: POST' -v http://localhost:8080/api/users/create")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
