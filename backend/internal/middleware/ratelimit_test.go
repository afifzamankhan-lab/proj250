package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTokenBucketRateLimiter(t *testing.T) {
	// minute e 60 ta (second e 1 ta token), burst 3
	limiter := NewIPRateLimiter(60, 3)
	ip := "192.168.1.100"

	// prothom 3 ta request pass (burst)
	for i := 1; i <= 3; i++ {
		allowed, remaining, retryAfter := limiter.Allow(ip)
		if !allowed || retryAfter != 0 {
			t.Fatalf("request #%d should have been allowed within burst", i)
		}
		if remaining != 3-i {
			t.Fatalf("request #%d: expected %d tokens remaining, got %d", i, 3-i, remaining)
		}
	}

	// shathe shathe 4 number ta block hobe
	allowed, _, retryAfter := limiter.Allow(ip)
	if allowed {
		t.Fatal("request #4 should have been rate limited")
	}
	if retryAfter < 1 {
		t.Fatalf("expected positive retry-after duration, got %d", retryAfter)
	}

	// onno IP er nijer alada bucket
	if ok, _, _ := limiter.Allow("192.168.1.200"); !ok {
		t.Fatal("different IP address should have its own separate token bucket")
	}

	// ~1 second por ekta token ferot ashe
	time.Sleep(1100 * time.Millisecond)
	if ok, _, _ := limiter.Allow(ip); !ok {
		t.Fatal("request should be allowed after refill interval")
	}
}

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func TestRateLimitMiddlewareHTTP(t *testing.T) {
	handler := RateLimitMiddleware(NewIPRateLimiter(60, 1))(okHandler()) // burst 1

	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.RemoteAddr = "10.0.0.1:1234"
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 on first request, got %d", rec1.Code)
	}
	if rec1.Header().Get("X-RateLimit-Limit") != "1" {
		t.Fatal("expected X-RateLimit-Limit header")
	}

	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "10.0.0.1:1234"
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected HTTP 429 Too Many Requests, got %d", rec2.Code)
	}
	if rec2.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header to be present on HTTP 429 response")
	}
}

// X-Forwarded-For bhuya diye keu jeno bucket reset korte na pare.
func TestRateLimitIgnoresSpoofedForwardedFor(t *testing.T) {
	handler := RateLimitMiddleware(NewIPRateLimiter(60, 1))(okHandler())

	codes := []int{}
	for _, fakeIP := range []string{"1.1.1.1", "2.2.2.2", "3.3.3.3"} {
		req := httptest.NewRequest("POST", "/login", nil)
		req.RemoteAddr = "10.0.0.9:5555"
		req.Header.Set("X-Forwarded-For", fakeIP)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		codes = append(codes, rec.Code)
	}
	if codes[1] != http.StatusTooManyRequests || codes[2] != http.StatusTooManyRequests {
		t.Fatalf("spoofed X-Forwarded-For bypassed the rate limiter: %v", codes)
	}
}
