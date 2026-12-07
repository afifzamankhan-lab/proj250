// Package notice - Afif Zaman Khan (2023331020), Day 8
// benchmark: chalao  go test -bench=. -benchmem ./internal/notice/
package notice

import (
	"context"
	"testing"
)

// board e 500 notice thakle feed (batch filter + urgent age sort + upor er 50 ta).
func BenchmarkFeed(b *testing.B) {
	s := newTestService()
	ctx := context.Background()
	for i := 0; i < 500; i++ {
		target := batches[i%len(batches)]
		if i%7 == 0 {
			target = "all"
		}
		req := validReq(target)
		req.IsUrgent = i%10 == 0
		if _, err := s.Create(ctx, teacher, req); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.Feed(ctx, student23, ""); err != nil {
			b.Fatal(err)
		}
	}
}

// ekta notice er validation + RBAC + save.
func BenchmarkCreate(b *testing.B) {
	s := newTestService()
	ctx := context.Background()
	req := validReq("2023")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.Create(ctx, cr23, req); err != nil {
			b.Fatal(err)
		}
	}
}
