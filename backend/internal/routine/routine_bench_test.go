// Package routine - Afif Zaman Khan (2023331020), Day 8
// benchmark: chalao  go test -bench=. -benchmem ./internal/routine/
package routine

import (
	"testing"
	"time"
)

// "ekhon kon class cholche?" - protibar dashboard load e call hoy.
func BenchmarkGetCurrentClass(b *testing.B) {
	s := NewService()
	now := time.Date(2026, 12, 6, 10, 30, 0, 0, time.Local) // robibar er ekta class er shomoy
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
