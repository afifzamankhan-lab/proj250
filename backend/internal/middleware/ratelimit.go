package middleware

import (
	"fmt"
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"sust-cse-portal/internal/utils"
)

// clientBucket tracks token bucket state for a single IP address
type clientBucket struct {
	tokens     float64
	lastRefill time.Time
	lastSeen   time.Time
}

// IPRateLimiter implements a high-performance in-memory token bucket rate limiter from scratch
type IPRateLimiter struct {
	mu         sync.Mutex
	clients    map[string]*clientBucket
	ratePerMin int           // Tokens refilled per minute
	burst      int           // Maximum bucket capacity
	cleanupInt time.Duration // Interval for removing inactive client IPs
}

// NewIPRateLimiter creates a thread-safe token bucket rate limiter with automatic garbage collection
func NewIPRateLimiter(ratePerMin, burst int) *IPRateLimiter {
	limiter := &IPRateLimiter{
		clients:    make(map[string]*clientBucket),
		ratePerMin: ratePerMin,
		burst:      burst,
		cleanupInt: 1 * time.Minute,
	}

	// Start background cleanup goroutine to prevent memory leaks from one-off IPs
	go limiter.cleanupLoop(10 * time.Minute)

	return limiter
}

// cleanupLoop periodically removes clients that have been idle longer than maxIdle
func (rl *IPRateLimiter) cleanupLoop(maxIdle time.Duration) {
	ticker := time.NewTicker(rl.cleanupInt)
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, client := range rl.clients {
			if now.Sub(client.lastSeen) > maxIdle {
				delete(rl.clients, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// Allow takes one token from this IP's bucket.
// Returns: allowed?, tokens left, and seconds to wait if blocked.
//
// Token bucket in simple words:
//   - every IP has a bucket that holds at most `burst` tokens
//   - each request costs 1 token
//   - tokens refill slowly (ratePerMin per minute)
//   - empty bucket => HTTP 429 Too Many Requests
func (rl *IPRateLimiter) Allow(ip string) (allowed bool, remaining int, retryAfter int) {
	rl.mu.Lock() // many requests run in parallel goroutines, so the map needs a lock
	defer rl.mu.Unlock()

	now := time.Now()
	refillRatePerSec := float64(rl.ratePerMin) / 60.0

	client, exists := rl.clients[ip]
	if !exists {
		client = &clientBucket{tokens: float64(rl.burst), lastRefill: now}
		rl.clients[ip] = client
	}

	// Refill tokens for the time that passed since the last request
	elapsed := now.Sub(client.lastRefill).Seconds()
	client.tokens = math.Min(float64(rl.burst), client.tokens+elapsed*refillRatePerSec)
	client.lastRefill = now
	client.lastSeen = now

	if client.tokens >= 1.0 {
		client.tokens -= 1.0
		return true, int(client.tokens), 0
	}

	// Seconds until 1 full token is back
	retryAfter = int(math.Ceil((1.0 - client.tokens) / refillRatePerSec))
	if retryAfter < 1 {
		retryAfter = 1
	}
	return false, 0, retryAfter
}

// RateLimitMiddleware wraps a handler and rejects requests from IPs whose bucket is empty.
// It also sets X-RateLimit-* headers so you can watch the limit in the browser Network tab.
func RateLimitMiddleware(limiter *IPRateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, remaining, retryAfter := limiter.Allow(clientIP(r))

			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limiter.burst))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))

			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
				utils.Error(w, http.StatusTooManyRequests, fmt.Sprintf("Too many requests. Please try again in %d second(s)", retryAfter), map[string]interface{}{
					"retry_after_seconds": retryAfter,
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// clientIP uses the real TCP connection address (RemoteAddr).
//
// We deliberately do NOT read X-Forwarded-For / X-Real-IP here: those are plain
// request headers that any client can fake, e.g.
//
//	curl -H "X-Forwarded-For: 1.2.3.$RANDOM" ...
//
// would get a brand-new bucket on every request and bypass the limiter.
// (Only trust those headers when the app runs behind your own reverse proxy.)
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
