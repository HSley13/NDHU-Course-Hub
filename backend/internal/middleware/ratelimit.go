// Rate limiting middleware to protect auth endpoints from brute force.
//
// How it works:
//   - Tracks request counts per IP address in a sync.Map
//   - Each IP gets a bucket that refills over time (token bucket algorithm)
//   - When the bucket is empty, requests get 429 Too Many Requests
//   - Stale buckets are cleaned up periodically to prevent memory leaks
package middleware

import (
	"net/http"
	"sync"
	"time"
)

// bucket tracks the remaining tokens and last refill time for one IP.
type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// RateLimiter holds the shared state for rate limiting.
type RateLimiter struct {
	buckets         sync.Map // map[string]*bucket — keyed by IP
	rate            float64  // tokens added per second
	maxTokens       float64  // max tokens a bucket can hold
	cleanupInterval time.Duration
}

// NewRateLimiter creates a limiter that allows `rate` requests/second
// with a burst of `burst` requests.
//
// For auth endpoints a good default is rate=1, burst=5:
//   - Allows a burst of 5 rapid login attempts (typos happen)
//   - Then slows down to 1 per second (stops brute force)
func NewRateLimiter(rate float64, burst int) *RateLimiter {
	rl := &RateLimiter{
		rate:            rate,
		maxTokens:       float64(burst),
		cleanupInterval: 5 * time.Minute,
	}

	// Background goroutine to remove stale buckets (IPs that stopped requesting)
	go rl.cleanup()

	return rl
}

// Allow checks if the given IP has tokens remaining.
// If yes, it consumes one token and returns true.
// If no, the request should be rejected with 429.
func (rl *RateLimiter) Allow(ip string) bool {
	now := time.Now()

	val, _ := rl.buckets.LoadOrStore(ip, &bucket{
		tokens:   rl.maxTokens,
		lastSeen: now,
	})
	b := val.(*bucket)

	// Refill tokens based on elapsed time since last request
	elapsed := now.Sub(b.lastSeen).Seconds()
	b.tokens += elapsed * rl.rate
	if b.tokens > rl.maxTokens {
		b.tokens = rl.maxTokens
	}
	b.lastSeen = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}

	return false
}

// Limit returns HTTP middleware that rate-limits by client IP.
func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr // In production behind a proxy, use X-Forwarded-For

		if !rl.Allow(ip) {
			w.Header().Set("Retry-After", "1")
			http.Error(w, `{"error":"too many requests"}`, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// cleanup removes buckets that haven't been touched in a while.
func (rl *RateLimiter) cleanup() {
	for {
		time.Sleep(rl.cleanupInterval)
		cutoff := time.Now().Add(-rl.cleanupInterval)
		rl.buckets.Range(func(key, value interface{}) bool {
			b := value.(*bucket)
			if b.lastSeen.Before(cutoff) {
				rl.buckets.Delete(key)
			}
			return true
		})
	}
}
