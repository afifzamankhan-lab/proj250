// Package labbooking - Authored by Usama (2023331088) - Day 7
package labbooking

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

var (
	cr23    = Caller{UserID: "u1", Role: "student", RegNo: "2023331020", Name: "Afif (CR 23)"}
	cr22    = Caller{UserID: "u2", Role: "student", RegNo: "2022331020", Name: "Sadia (CR 22)"}
	student = Caller{UserID: "u3", Role: "student", RegNo: "2023331088", Name: "Usama"}
	teacher = Caller{UserID: "t1", Role: "teacher", Name: "Dr. Rahman"}
)

func newTestService() *Service {
	s := NewService(NewMemoryStore(""), []string{"2023331020", "2022331020"}, []string{"2021", "2022", "2023", "2024", "2025"})
	s.now = func() time.Time { return time.Date(2026, 12, 3, 10, 15, 0, 0, dhaka) }
	return s
}

func req(lab, start, end string) BookRequest {
	return BookRequest{LabID: lab, Date: "2026-12-06", Start: start, End: end, Purpose: "DSA lab", CourseCode: "CSE 2258"}
}

func TestOnlyCRsAndTeachersCanBook(t *testing.T) {
	s := newTestService()
	if _, err := s.Book(context.Background(), student, req("lab-630", "10:00", "12:00")); !errors.Is(err, ErrForbidden) {
		t.Fatalf("normal student must not book, got %v", err)
	}
	b, err := s.Book(context.Background(), cr23, BookRequest{LabID: "lab-630", Date: "2026-12-06", Start: "10:00", End: "12:00", Purpose: "DSA lab", Batch: "2021"})
	if err != nil || b.Batch != "2023" {
		t.Fatalf("a CR always books for their own batch (got %v, %v)", b, err)
	}
}

func TestOverlapIsRejectedBackToBackIsFine(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	if _, err := s.Book(ctx, cr23, req("lab-630", "10:00", "12:00")); err != nil {
		t.Fatal(err)
	}
	var conflict *ConflictError
	if _, err := s.Book(ctx, cr22, req("lab-630", "11:00", "13:00")); !errors.As(err, &conflict) || conflict.With.Batch != "2023" {
		t.Fatalf("overlap in Lab 630 must be a conflict, got %v", err)
	}
	if _, err := s.Book(ctx, cr22, req("lab-630", "12:00", "13:00")); err != nil {
		t.Fatalf("back-to-back booking should be allowed: %v", err)
	}
	if _, err := s.Book(ctx, cr22, req("lab-303", "10:00", "11:00")); err != nil {
		t.Fatalf("another lab at the same time should be allowed: %v", err)
	}
	// CSE 23 already sits in Lab 630 at 10-12, so it can't also take Lab 304 at 11.
	if _, err := s.Book(ctx, cr23, req("lab-304", "11:00", "11:30")); !errors.As(err, &conflict) {
		t.Fatalf("one batch in two labs at once must be rejected, got %v", err)
	}
}

func TestValidation(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	cases := []struct {
		r    BookRequest
		want error
	}{
		{BookRequest{LabID: "lab-999", Date: "2026-12-06", Start: "10:00", End: "11:00", Purpose: "x lab"}, ErrUnknownLab},
		{BookRequest{LabID: "lab-630", Date: "2026-12-02", Start: "10:00", End: "11:00", Purpose: "x lab"}, ErrPastDate},
		{BookRequest{LabID: "lab-630", Date: "2027-02-01", Start: "10:00", End: "11:00", Purpose: "x lab"}, ErrTooFar},
		{BookRequest{LabID: "lab-630", Date: "2026-12-06", Start: "10:10", End: "11:00", Purpose: "x lab"}, ErrBadTime},
		{BookRequest{LabID: "lab-630", Date: "2026-12-06", Start: "07:00", End: "09:00", Purpose: "x lab"}, ErrOutsideHours},
		{BookRequest{LabID: "lab-630", Date: "2026-12-06", Start: "09:00", End: "13:00", Purpose: "x lab"}, ErrBadDuration},
		{BookRequest{LabID: "lab-630", Date: "2026-12-06", Start: "11:00", End: "10:00", Purpose: "x lab"}, ErrBadDuration},
		{BookRequest{LabID: "lab-630", Date: "2026-12-03", Start: "10:00", End: "11:00", Purpose: "x lab"}, ErrStartPassed},
		{BookRequest{LabID: "lab-630", Date: "2026-12-06", Start: "10:00", End: "11:00", Purpose: "x"}, ErrBadPurpose},
	}
	for _, c := range cases {
		if _, err := s.Book(ctx, cr23, c.r); !errors.Is(err, c.want) {
			t.Errorf("%+v: expected %v, got %v", c.r, c.want, err)
		}
	}
	if _, err := s.Book(ctx, teacher, req("lab-630", "14:00", "15:00")); !errors.Is(err, ErrBadBatch) {
		t.Errorf("teacher must choose a valid batch, got %v", err)
	}
}

// 20 CRs press "Book" for the same slot at the same time: exactly one must win.
func TestNoDoubleBookingUnderRace(t *testing.T) {
	s := newTestService()
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Book(context.Background(), teacher, BookRequest{LabID: "lab-304", Date: "2026-12-07",
				Start: "09:00", End: "10:00", Purpose: "race test", Batch: "2024"}); err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("expected exactly 1 successful booking, got %d", wins)
	}
}

func TestCancelAndFreeSlots(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	b, _ := s.Book(ctx, cr23, req("lab-630", "10:00", "12:00"))
	day, _ := s.Day(ctx, "2026-12-06")
	free := day.Free["lab-630"]
	if len(free) != 2 || free[0] != (Slot{"08:00", "10:00"}) || free[1] != (Slot{"12:00", "18:00"}) {
		t.Fatalf("free slots wrong: %+v", free)
	}
	if err := s.Cancel(ctx, cr22, b.ID); !errors.Is(err, ErrCannotCancel) {
		t.Fatalf("another CR must not cancel it, got %v", err)
	}
	if err := s.Cancel(ctx, teacher, b.ID); err != nil {
		t.Fatalf("teacher can cancel any booking: %v", err)
	}
}
