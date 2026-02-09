package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// TokenBucket implements the token bucket rate limiting algorithm
type TokenBucket struct {
	tokens    float64
	capacity  float64
	refillRate float64 // tokens per second
	lastRefill time.Time
	mu        sync.Mutex
}

// NewTokenBucket creates a new token bucket
func NewTokenBucket(capacity float64, refillRate float64) *TokenBucket {
	return &TokenBucket{
		tokens:     capacity,
		capacity:   capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// TakeToken attempts to take a token from the bucket
// Returns true if successful, false if rate limited
func (tb *TokenBucket) TakeToken() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	// Refill tokens based on time elapsed
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.refillRate
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}
	tb.lastRefill = now

	// Try to take a token
	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}

	return false
}

// RateLimiter manages rate limiting for multiple clients
type RateLimiter struct {
	buckets map[string]*TokenBucket
	mu      sync.Mutex
	capacity float64
	refillRate float64
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerSecond float64, burstSize float64) *RateLimiter {
	return &RateLimiter{
		buckets:   make(map[string]*TokenBucket),
		capacity:  burstSize,
		refillRate: requestsPerSecond,
	}
}

// Allow checks if a request from the given client should be allowed
func (rl *RateLimiter) Allow(clientID string) bool {
	rl.mu.Lock()
	bucket, exists := rl.buckets[clientID]
	if !exists {
		bucket = NewTokenBucket(rl.capacity, rl.refillRate)
		rl.buckets[clientID] = bucket
	}
	rl.mu.Unlock()

	return bucket.TakeToken()
}

// getClientID extracts client identifier from request
// In production, use IP address, user ID, or API key
func getClientID(r *http.Request) string {
	// Try to get real IP from X-Forwarded-For header
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	// Fallback to remote address
	return r.RemoteAddr
}

// rateLimitMiddleware applies rate limiting per client
func rateLimitMiddleware(limiter *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientID := getClientID(r)

			if !limiter.Allow(clientID) {
				log.Printf("[RateLimit] ❌ Rate limit exceeded for %s", clientID)
				w.Header().Set("X-RateLimit-Limit", "5")
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)
				fmt.Fprintf(w, "Rate limit exceeded. Please try again later.\n")
				return
			}

			log.Printf("[RateLimit] ✓ Request allowed for %s", clientID)
			w.Header().Set("X-RateLimit-Limit", "5")
			next.ServeHTTP(w, r)
		})
	}
}

// Simple rate limiter using a sliding window (alternative approach)
type SlidingWindowLimiter struct {
	requests map[string][]time.Time
	mu       sync.Mutex
	window   time.Duration
	maxRequests int
}

// NewSlidingWindowLimiter creates a sliding window rate limiter
func NewSlidingWindowLimiter(maxRequests int, window time.Duration) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		requests: make(map[string][]time.Time),
		window:   window,
		maxRequests: maxRequests,
	}
}

// Allow checks if request should be allowed using sliding window
func (swl *SlidingWindowLimiter) Allow(clientID string) bool {
	swl.mu.Lock()
	defer swl.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-swl.window)

	// Get requests for this client
	requests, exists := swl.requests[clientID]
	if !exists {
		requests = []time.Time{}
	}

	// Remove old requests outside the window
	validRequests := []time.Time{}
	for _, reqTime := range requests {
		if reqTime.After(windowStart) {
			validRequests = append(validRequests, reqTime)
		}
	}

	// Check if limit exceeded
	if len(validRequests) >= swl.maxRequests {
		swl.requests[clientID] = validRequests
		return false
	}

	// Add current request
	validRequests = append(validRequests, now)
	swl.requests[clientID] = validRequests
	return true
}

// slidingWindowMiddleware applies sliding window rate limiting
func slidingWindowMiddleware(limiter *SlidingWindowLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientID := getClientID(r)

			if !limiter.Allow(clientID) {
				log.Printf("[SlidingWindow] ❌ Rate limit exceeded for %s", clientID)
				w.WriteHeader(http.StatusTooManyRequests)
				fmt.Fprintf(w, "Rate limit exceeded. Max 10 requests per minute.\n")
				return
			}

			log.Printf("[SlidingWindow] ✓ Request allowed for %s", clientID)
			next.ServeHTTP(w, r)
		})
	}
}

// Handlers

func apiHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "API Response: Request processed successfully!\n")
	fmt.Fprintf(w, "Timestamp: %s\n", time.Now().Format(time.RFC3339))
}

func strictAPIHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Strict API Response: This endpoint has stricter rate limits!\n")
	fmt.Fprintf(w, "Timestamp: %s\n", time.Now().Format(time.RFC3339))
}

func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

func main() {
	mux := http.NewServeMux()

	// Token bucket: 5 requests per second, burst of 10
	tokenBucketLimiter := NewRateLimiter(5, 10)

	// Sliding window: 10 requests per minute
	slidingWindowLimiter := NewSlidingWindowLimiter(10, time.Minute)

	// Standard API with token bucket rate limiting
	mux.Handle("/api/standard", chain(
		http.HandlerFunc(apiHandler),
		rateLimitMiddleware(tokenBucketLimiter),
	))

	// Strict API with sliding window rate limiting
	mux.Handle("/api/strict", chain(
		http.HandlerFunc(strictAPIHandler),
		slidingWindowMiddleware(slidingWindowLimiter),
	))

	// Unrestricted endpoint for comparison
	mux.HandleFunc("/api/unrestricted", apiHandler)

	log.Println("Server starting on :8080")
	log.Println("\nRate Limiting Configuration:")
	log.Println("  /api/standard - Token Bucket: 5 req/s, burst 10")
	log.Println("  /api/strict   - Sliding Window: 10 req/minute")
	log.Println("  /api/unrestricted - No rate limiting")
	log.Println("\nTry these commands:")
	log.Println("1. for i in {1..20}; do curl http://localhost:8080/api/standard; done")
	log.Println("2. for i in {1..15}; do curl http://localhost:8080/api/strict; sleep 1; done")
	log.Println("\nWatch the console to see which requests get rate limited!")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
