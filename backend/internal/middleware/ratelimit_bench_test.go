// Day 8 (Afif): rate limiter protita request e koto shomoy barai?
// chalao:  go test -bench=. -benchmem ./internal/middleware/
package middleware

import (
	"fmt"
	"testing"
)

func BenchmarkRateLimiterAllowOneIP(b *testing.B) {
	rl := NewIPRateLimiter(1_000_000, 1_000_000)
	for i := 0; i < b.N; i++ {
		rl.Allow("203.0.113.7")
	}
}

// onek user ekshathe (parallel goroutine, 1000 ta IP).
func BenchmarkRateLimiterAllowParallel(b *testing.B) {
	rl := NewIPRateLimiter(1_000_000, 1_000_000)
	ips := make([]string, 1000)
	for i := range ips {
		ips[i] = fmt.Sprintf("10.0.%d.%d", i/250, i%250)
	}
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			rl.Allow(ips[i%len(ips)])
			i++
		}
	})
}
