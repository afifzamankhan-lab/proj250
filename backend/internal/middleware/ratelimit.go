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

// clientBucket: ekta IP er token bucket er obostha
type clientBucket struct {
	tokens     float64
	lastRefill time.Time
	lastSeen   time.Time
}

// IPRateLimiter: nijer banano token bucket rate limiter, memory te thake
type IPRateLimiter struct {
	mu         sync.Mutex
	clients    map[string]*clientBucket
	ratePerMin int           // minute e koyta token ferot ashe
	burst      int           // bucket e sorbochcho koyta token
	cleanupInt time.Duration // koto por por idle IP gula muchi
}

// NewIPRateLimiter: thread-safe limiter banay, puran IP nije nije muche
func NewIPRateLimiter(ratePerMin, burst int) *IPRateLimiter {
	limiter := &IPRateLimiter{
		clients:    make(map[string]*clientBucket),
		ratePerMin: ratePerMin,
		burst:      burst,
		cleanupInt: 1 * time.Minute,
	}

	// background e cleanup goroutine chalai, nahole ekbar ashe chole jawa IP diye memory bhore jabe
	go limiter.cleanupLoop(10 * time.Minute)

	return limiter
}

// cleanupLoop: maxIdle er beshi shomoy chup thaka client der muche dey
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

// Allow: ei IP er bucket theke ekta token ney.
// ferot dey: allow kina, koyta token baki, block hole koto second wait.
//
// token bucket shohoj kore:
// - protita IP er ekta bucket, tate sorbochcho `burst` ta token
// - protita request e 1 ta token kharoch
// - token aste aste ferot ashe (minute e ratePerMin ta)
// - bucket khali => HTTP 429 Too Many Requests
func (rl *IPRateLimiter) Allow(ip string) (allowed bool, remaining int, retryAfter int) {
	rl.mu.Lock() // onek request ekshathe alada goroutine e chole, tai map e lock lage
	defer rl.mu.Unlock()

	now := time.Now()
	refillRatePerSec := float64(rl.ratePerMin) / 60.0

	client, exists := rl.clients[ip]
	if !exists {
		client = &clientBucket{tokens: float64(rl.burst), lastRefill: now}
		rl.clients[ip] = client
	}

	// shesh request er por joto shomoy gese, shei hisabe token ferot dei
	elapsed := now.Sub(client.lastRefill).Seconds()
	client.tokens = math.Min(float64(rl.burst), client.tokens+elapsed*refillRatePerSec)
	client.lastRefill = now
	client.lastSeen = now

	if client.tokens >= 1.0 {
		client.tokens -= 1.0
		return true, int(client.tokens), 0
	}

	// ekta pura token ferot ashte koto second
	retryAfter = int(math.Ceil((1.0 - client.tokens) / refillRatePerSec))
	if retryAfter < 1 {
		retryAfter = 1
	}
	return false, 0, retryAfter
}

// RateLimitMiddleware: je IP er bucket khali tar request firiye dey.
// X-RateLimit-* header o dey, browser er Network tab e limit dekha jay.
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

// clientIP: asol TCP connection er address (RemoteAddr) nei.
//
// X-Forwarded-For / X-Real-IP iccha kore pori na: egula shadharon header,
// jekeu bhuya dite pare, jemon
//
// curl -H "X-Forwarded-For: 1.2.3.$RANDOM" ...
//
// protibar notun bucket peye limiter faki dito.
// (nijer reverse proxy er pichone chalale tokhon i shudhu oi header trust kora jay)
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
