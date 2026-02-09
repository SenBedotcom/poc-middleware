package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// =====================================================
// Testing Utilities
// =====================================================

// mockHandler is a simple handler for testing
func mockHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// =====================================================
// Logging Middleware Tests
// =====================================================

func TestLoggingMiddleware(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := LoggingMiddleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// =====================================================
// Auth Middleware Tests
// =====================================================

func TestAuthMiddleware_NoAuthHeader(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := AuthMiddleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Missing authorization header") {
		t.Errorf("Expected error message about missing header")
	}
}

func TestAuthMiddleware_InvalidFormat(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := AuthMiddleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "InvalidFormat")
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := AuthMiddleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid_token")
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuthMiddleware_ValidToken(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if user is in context
		user := GetUserFromContext(r.Context())
		if user == nil {
			t.Error("Expected user in context")
		}
		if user.Username != "user1" {
			t.Errorf("Expected username 'user1', got '%s'", user.Username)
		}
		w.WriteHeader(http.StatusOK)
	})
	middleware := AuthMiddleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer user_token")
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// =====================================================
// Role Middleware Tests
// =====================================================

func TestRequireRoleMiddleware_NoUser(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := RequireRoleMiddleware("admin")(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestRequireRoleMiddleware_WrongRole(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := RequireRoleMiddleware("admin")(handler)

	// Create request with user context
	req := httptest.NewRequest("GET", "/test", nil)
	user := &User{ID: "1", Username: "user1", Role: "user"}
	ctx := context.WithValue(req.Context(), userContextKey, user)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Expected status 403, got %d", w.Code)
	}
}

func TestRequireRoleMiddleware_CorrectRole(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := RequireRoleMiddleware("admin")(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	user := &User{ID: "2", Username: "admin1", Role: "admin"}
	ctx := context.WithValue(req.Context(), userContextKey, user)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// =====================================================
// Request ID Middleware Tests
// =====================================================

func TestRequestIDMiddleware_GeneratesID(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := RequestIDMiddleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	requestID := w.Header().Get("X-Request-ID")
	if requestID == "" {
		t.Error("Expected request ID in response header")
	}
}

func TestRequestIDMiddleware_UsesExistingID(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := GetRequestIDFromContext(r.Context())
		if requestID != "test-id-123" {
			t.Errorf("Expected request ID 'test-id-123', got '%s'", requestID)
		}
		w.WriteHeader(http.StatusOK)
	})
	middleware := RequestIDMiddleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Request-ID", "test-id-123")
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Header().Get("X-Request-ID") != "test-id-123" {
		t.Error("Expected same request ID in response")
	}
}

// =====================================================
// Rate Limit Middleware Tests
// =====================================================

func TestRateLimitMiddleware_AllowsUnderLimit(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := RateLimitMiddleware(5, time.Minute)(handler)

	// Make 3 requests (under limit of 5)
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		middleware.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Request %d: Expected status 200, got %d", i+1, w.Code)
		}
	}
}

func TestRateLimitMiddleware_BlocksOverLimit(t *testing.T) {
	handler := http.HandlerFunc(mockHandler)
	middleware := RateLimitMiddleware(3, time.Minute)(handler)

	// Make requests up to limit
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		middleware.ServeHTTP(w, req)
	}

	// This request should be blocked
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusTooManyRequests {
		t.Errorf("Expected status 429, got %d", w.Code)
	}
}

// =====================================================
// Timeout Middleware Tests
// =====================================================

func TestTimeoutMiddleware_CompletesInTime(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	middleware := TimeoutMiddleware(200 * time.Millisecond)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// =====================================================
// Chain Middleware Tests
// =====================================================

func TestChain_AppliesMiddlewareInOrder(t *testing.T) {
	order := []string{}

	middleware1 := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			order = append(order, "m1-before")
			next.ServeHTTP(w, r)
			order = append(order, "m1-after")
		})
	}

	middleware2 := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			order = append(order, "m2-before")
			next.ServeHTTP(w, r)
			order = append(order, "m2-after")
		})
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		order = append(order, "handler")
		w.WriteHeader(http.StatusOK)
	})

	chained := Chain(handler, middleware1, middleware2)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	chained.ServeHTTP(w, req)

	expectedOrder := []string{"m1-before", "m2-before", "handler", "m2-after", "m1-after"}
	if len(order) != len(expectedOrder) {
		t.Errorf("Expected %d items, got %d", len(expectedOrder), len(order))
	}

	for i, expected := range expectedOrder {
		if order[i] != expected {
			t.Errorf("Order[%d]: Expected '%s', got '%s'", i, expected, order[i])
		}
	}
}

// =====================================================
// Integration Tests
// =====================================================

func TestFullMiddlewareStack(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := GetUserFromContext(r.Context())
		if user == nil {
			t.Error("Expected user in context")
		}
		
		requestID := GetRequestIDFromContext(r.Context())
		if requestID == "" {
			t.Error("Expected request ID in context")
		}
		
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Success"))
	})

	// Stack all middleware
	stacked := Chain(handler,
		LoggingMiddleware,
		AuthMiddleware,
		RequireRoleMiddleware("admin"),
		RequestIDMiddleware,
	)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer admin_token")
	req.Header.Set("X-Request-ID", "test-123")
	w := httptest.NewRecorder()

	stacked.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != "Success" {
		t.Errorf("Expected body 'Success', got '%s'", w.Body.String())
	}
}

// =====================================================
// Benchmark Tests
// =====================================================

func BenchmarkAuthMiddleware(b *testing.B) {
	handler := http.HandlerFunc(mockHandler)
	middleware := AuthMiddleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer user_token")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		middleware.ServeHTTP(w, req)
	}
}

func BenchmarkChainedMiddleware(b *testing.B) {
	handler := http.HandlerFunc(mockHandler)
	chained := Chain(handler,
		LoggingMiddleware,
		AuthMiddleware,
		RequestIDMiddleware,
	)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer user_token")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		chained.ServeHTTP(w, req)
	}
}
