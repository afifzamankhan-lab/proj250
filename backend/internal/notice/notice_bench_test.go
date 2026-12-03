// Package notice - Authored by Afif Zaman Khan (2023331020) - Day 8
// Benchmarks: run with  go test -bench=. -benchmem ./internal/notice/
package notice

import (
	"context"
	"testing"
)

// Feed with 500 notices on the board (filter by batch + urgent-first sort + top 50).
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

// Validation + RBAC + save of one notice.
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
