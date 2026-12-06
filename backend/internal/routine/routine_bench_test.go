// Package routine - Authored by Afif Zaman Khan (2023331020) - Day 8
// Benchmarks: run with  go test -bench=. -benchmem ./internal/routine/
package routine

import (
	"testing"
	"time"
)

// "Which class is running now?" - called on every dashboard load.
func BenchmarkGetCurrentClass(b *testing.B) {
	s := NewService()
	now := time.Date(2026, 12, 6, 10, 30, 0, 0, time.Local) // a Sunday class hour
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.GetCurrentClass("B", now)
	}
}

func BenchmarkCheckRoomConflict(b *testing.B) {
	s := NewService()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.CheckRoomBookingConflict(0, 9*60, 11*60, "Room 303")
	}
}

func BenchmarkWeeklyGrid(b *testing.B) {
	s := NewService()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.GetWeeklyGrid("B")
	}
}
