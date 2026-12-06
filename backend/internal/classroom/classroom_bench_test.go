// Package classroom - Authored by Afif Zaman Khan (2023331020) - Day 8
// Benchmarks: run with  go test -bench=. -benchmem ./internal/classroom/
package classroom

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// bigClass builds a realistic semester: 60 students, every course of batch 2023
// with 40 class days already marked (about one semester of classes).
func bigClass(b *testing.B) (*Service, []string) {
	b.Helper()
	var students []Student
	var regs []string
	for i := 1; i <= 60; i++ {
		reg := fmt.Sprintf("2023331%03d", i)
		students = append(students, Student{RegNo: reg, Name: "Student " + reg})
		regs = append(regs, reg)
	}
	roster := func(_ context.Context, batch string) ([]Student, error) { return students, nil }
	s := NewService(NewMemoryStore(""), DefaultOfferings, roster)
	s.now = func() time.Time { return time.Date(2026, 12, 3, 10, 0, 0, 0, dhaka) }

	ctx := context.Background()
	start := time.Date(2026, 8, 1, 0, 0, 0, 0, dhaka)
	for _, o := range DefaultOfferings {
		if o.Batch != "2023" {
			continue
		}
		for d := 0; d < 40; d++ {
			sess := Session{OfferingID: o.ID, Date: start.AddDate(0, 0, d*2).Format("2006-01-02"), Present: []string{}, Absent: []string{}}
			for i, r := range regs {
				if (i+d)%6 == 0 {
					sess.Absent = append(sess.Absent, r)
				} else {
					sess.Present = append(sess.Present, r)
				}
			}
			_ = s.store.SaveSession(ctx, sess)
		}
	}
	return s, regs
}

// One student opening "My Class": 6 courses x 40 class days.
func BenchmarkStudentOverview(b *testing.B) {
	s, _ := bigClass(b)
	c := Caller{Role: "student", RegNo: "2023331020"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.StudentOverview(context.Background(), c); err != nil {
			b.Fatal(err)
		}
	}
}

// Teacher saving attendance for a 60-student class in one request.
func BenchmarkMarkAttendance(b *testing.B) {
	s, regs := bigClass(b)
	t := Caller{Role: "teacher", Email: "rahman.dsa@sust.edu", Name: "Dr. Rahman"}
	req := MarkRequest{Date: "2026-12-03", Present: regs[:50]}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.MarkAttendance(context.Background(), t, "cse2257-2023", req); err != nil {
			b.Fatal(err)
		}
	}
}

// Teacher opening the 75% report of a 60-student class.
func BenchmarkTeacherReport(b *testing.B) {
	s, _ := bigClass(b)
	t := Caller{Role: "teacher", Email: "rahman.dsa@sust.edu"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.Report(context.Background(), t, "cse2257-2023"); err != nil {
			b.Fatal(err)
		}
	}
}
